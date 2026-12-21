package githubprovider_test

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// issueTypeConfiguration is the spec's "issue type configuration": the label configuration's
// provider with only github_issue_type.task.
var issueTypeConfiguration = issueTypeFor("Task", "gray")

// issueTypeFor is an issue type configuration whose type has name and color.
func issueTypeFor(name, color string) string {
	head, _, _ := strings.Cut(labelConfiguration, `resource "github_label"`)
	return head + `resource "github_issue_type" "task" {
  name        = "` + name + `"
  color       = "` + color + `"
  description = "A unit of work"
}
`
}

// issueTypeAPI is newAPI's fake, where tunnel49 holds the issue types Bug (red) and Feature
// (blue), and issue 1 of tunnel49/tackler has the type Bug.
func issueTypeAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := newAPI(t)
	api.SetIssueType("tunnel49", githubapi.IssueType{Name: "Bug", Color: "red", Description: "Something is wrong", Enabled: true})
	api.SetIssueType("tunnel49", githubapi.IssueType{Name: "Feature", Color: "blue", Description: "A request", Enabled: true})
	api.TypeIssue("tunnel49/tackler", 1, "Bug")
	return api
}

// applied is w with its configuration planned with read-token and the plan applied with
// write-token.
func applied(w *workDir) *workDir {
	w.t.Helper()
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	return w
}

// Scenario: A missing issue type is created
func TestAMissingIssueTypeIsCreated(t *testing.T) {
	api := issueTypeAPI(t)
	w := applied(newWorkDir(t, issueTypeConfiguration).at(api))

	got, ok := api.IssueTypeNamed("tunnel49", "Task")
	want := githubapi.IssueType{NodeID: got.NodeID, Name: "Task", Color: "gray", Description: "A unit of work", Enabled: true}
	if !ok || got != want {
		t.Fatalf("tunnel49 holds the issue type %+v (found %v), want %+v", got, ok, want)
	}
	if id := w.stateValues("github_issue_type.task")["id"]; got.NodeID == "" || id != got.NodeID {
		t.Errorf("the state's id is %v, want GitHub's ID of Task, %q", id, got.NodeID)
	}
	written := writes(api.Requests())
	if len(written) != 1 || written[0].Path != "/orgs/tunnel49/issue-types" {
		t.Fatalf("the writes were %+v, want exactly one, creating the type", written)
	}
	var fields map[string]any
	_ = json.Unmarshal([]byte(written[0].Body), &fields)
	if want := map[string]any{"name": "Task", "color": "gray", "description": "A unit of work", "is_enabled": true}; !reflect.DeepEqual(fields, want) {
		t.Errorf("the write held %s, want exactly the configured fields %v", written[0].Body, want)
	}
}
