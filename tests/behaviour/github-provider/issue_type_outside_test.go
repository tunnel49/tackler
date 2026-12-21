package githubprovider_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// onlyIssueTypeFields fails the test unless written is exactly one write, not a PUT, to the
// type with node ID id, holding exactly fields (by their GraphQL names) beside the type's ID.
func onlyIssueTypeFields(t *testing.T, written []githubapi.Request, id string, fields map[string]any) {
	t.Helper()
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	var body struct {
		Variables struct {
			Input map[string]any `json:"input"`
		} `json:"variables"`
	}
	_ = json.Unmarshal([]byte(written[0].Body), &body)
	want := map[string]any{"issueTypeId": id}
	for k, v := range fields {
		want[k] = v
	}
	if written[0].Method == http.MethodPut || written[0].Path != "/graphql" || !reflect.DeepEqual(body.Variables.Input, want) {
		t.Errorf("the write was %s %s %s, want one update of the type holding %v only", written[0].Method, written[0].Path, written[0].Body, fields)
	}
}

// Scenario: An issue type changed outside Tackler is set back
func TestAnIssueTypeChangedOutsideTacklerIsSetBack(t *testing.T) {
	api := issueTypeAPI(t)
	w := applied(newWorkDir(t, issueTypeConfiguration).at(api))
	task, _ := api.IssueTypeNamed("tunnel49", "Task")
	task.Color = "green"
	api.SetIssueType("tunnel49", task)

	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=back", "-var=token=read-token")
	proposed := w.proposed("back")
	if len(proposed) != 1 || proposed[0].Address != "github_issue_type.task" || !slices.Equal(proposed[0].Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %+v, want one update in place of github_issue_type.task", proposed)
	}
	for k, after := range proposed[0].Change.After {
		if before := proposed[0].Change.Before[k]; !reflect.DeepEqual(before, after) && k != "color" {
			t.Errorf("the plan changes %s from %v to %v, want color changed only", k, before, after)
		}
	}

	w.must("apply", "-input=false", "-var=token=write-token", "back")
	onlyIssueTypeFields(t, writes(api.Requests()[before:]), task.NodeID, map[string]any{"color": "GRAY"})
	if got, _ := api.IssueTypeNamed("tunnel49", "Task"); got.Color != "gray" {
		t.Errorf("Task's colour is %q, want gray again", got.Color)
	}
}

// Scenario: An issue type changed outside Tackler is set back (case: GitHub can't carry out
// the update, and the apply fails with GitHub's own message)
func TestAnIssueTypeUpdateGitHubCantCarryOutFailsWithItsMessage(t *testing.T) {
	api := issueTypeAPI(t)
	w := applied(newWorkDir(t, issueTypeConfiguration).at(api))
	w.write(issueTypeFor("Task", "green"))
	w.must("plan", "-input=false", "-out=green", "-var=token=read-token")
	api.DeleteIssueType("tunnel49", "Task")

	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "green")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	said := strings.Join(strings.Fields(out), " ")
	for _, want := range []string{"Task", "tunnel49", "Could not resolve to a node"} {
		if !strings.Contains(said, want) {
			t.Errorf("the apply's output doesn't hold %q:\n%s", want, out)
		}
	}
}
