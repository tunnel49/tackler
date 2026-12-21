package githubprovider_test

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: Matching Status options are left as they are
func TestMatchingStatusOptionsAreLeftAsTheyAre(t *testing.T) {
	api := statusAPI(t)
	w := applied(newWorkDir(t, statusConfiguration).at(api))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
	if proposed := w.proposed("again"); len(proposed) != 0 {
		t.Errorf("the plan proposes %+v, want no change", proposed)
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
}

// Scenario: An option changed outside Tackler is set back
func TestAnOptionChangedOutsideTacklerIsSetBack(t *testing.T) {
	api := statusAPI(t)
	w := applied(newWorkDir(t, statusConfiguration).at(api))
	f := statusNow(api)
	f.Options[1].Color = "RED"
	api.SetProjectField("tunnel49", 2, f)

	oneStatusWrite(t, updatedStatus(t, w, api, statusConfiguration), f.NodeID)
	if got := withoutIDs(statusNow(api).Options); !reflect.DeepEqual(got, configuredOptions) {
		t.Errorf("the Status field has %+v, want %+v", got, configuredOptions)
	}
	itemsHave(t, api, "In progress", "Done")
}

// Scenario: Planning Status options from the state alone makes no request
func TestPlanningStatusOptionsFromTheStateAloneMakesNoRequest(t *testing.T) {
	api := statusAPI(t)
	w := applied(newWorkDir(t, statusConfiguration).at(api))
	w.write(statusFor("2", backlog, strings.Replace(todo, "blue", "pink", 1), inProgress, done))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=false", "-out=pink", "-var=token=none")
	proposed := w.proposed("pink")
	if len(proposed) != 1 || proposed[0].Address != weave || !slices.Equal(proposed[0].Change.Actions, []string{"update"}) {
		t.Errorf("the plan proposes %+v, want one update in place of %s", proposed, weave)
	}
	if got := api.Requests()[before:]; len(got) != 0 {
		t.Errorf("the fake GitHub API got %d requests during the plan, want none: %+v", len(got), got)
	}
}

// Scenario: Status options taken out are only forgotten
func TestStatusOptionsTakenOutAreOnlyForgotten(t *testing.T) {
	api := statusAPI(t)
	w := applied(newWorkDir(t, statusConfiguration).at(api))
	head, _, _ := strings.Cut(statusConfiguration, `resource "github_project_status_options"`)
	w.write(head)
	before := len(api.Requests())
	if out, code := w.tofu("apply", "-input=false", "-auto-approve", "-var=token=write-token"); code != 0 {
		t.Fatalf("the apply taking the options out exited %d, want 0:\n%s", code, out)
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if got := withoutIDs(statusNow(api).Options); !reflect.DeepEqual(got, configuredOptions) {
		t.Errorf("the Status field has %+v, want it unchanged, %+v", got, configuredOptions)
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, weave) {
		t.Errorf("the state still holds %s:\n%s", weave, state)
	}
}

// statusImport is a Status configuration for project with an import block taking id into it.
func statusImport(project, id string) string {
	return statusFor(project, backlog, todo, inProgress, done) + `
import {
  to = github_project_status_options.weave
  id = "` + id + `"
}
`
}

// Scenario: Status options are imported with no change
func TestStatusOptionsAreImportedWithNoChange(t *testing.T) {
	api := statusAPI(t)
	api.SetProjectField("tunnel49", 2, githubapi.ProjectField{Name: "Status", Options: configuredOptions})
	w := newWorkDir(t, statusImport("2", "2")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	changes := w.changes("tfplan")
	if len(changes) != 1 || changes[0].Address != weave ||
		changes[0].Change.Importing == nil || changes[0].Change.Importing.ID != "2" ||
		!slices.Equal(changes[0].Change.Actions, []string{"no-op"}) {
		t.Fatalf("the plan proposes %+v, want only an import of 2 into %s", changes, weave)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	option := func(name, color, description string) any {
		return map[string]any{"name": name, "color": color, "description": description}
	}
	want := map[string]any{"id": statusNow(api).NodeID, "project": float64(2), "options": []any{
		option("Backlog", "gray", "Not planned for now"), option("Todo", "blue", ""),
		option("In progress", "yellow", ""), option("Done", "green", ""),
	}}
	if got := w.stateValues(weave); !reflect.DeepEqual(got, want) {
		t.Errorf("the state records %s as %v, want %v", weave, got, want)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
}

// Scenario: An import of a missing project's options fails
func TestAnImportOfAMissingProjectsOptionsFails(t *testing.T) {
	api := statusAPI(t)
	w := newWorkDir(t, statusImport("9", "9")).at(api)
	w.must("init", "-input=false")
	out, code := w.tofu("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	if !strings.Contains(flat(out), "project 9") || !strings.Contains(flat(out), "tunnel49") {
		t.Errorf("the plan's output doesn't name project 9 and tunnel49:\n%s", out)
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_project_status_options") {
		t.Errorf("the state holds a github_project_status_options:\n%s", state)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
}

// Scenario: A Status options import id that isn't a number fails
func TestAStatusOptionsImportIDThatIsntANumberFails(t *testing.T) {
	api := statusAPI(t)
	w := newWorkDir(t, statusImport("2", "Weave")).at(api)
	w.must("init", "-input=false")
	out, code := w.tofu("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	if !strings.Contains(flat(out), "project's number") {
		t.Errorf("the plan's output doesn't say the id must be the project's number:\n%s", out)
	}
	if got := api.Requests(); len(got) != 0 {
		t.Errorf("the fake GitHub API got %d requests, want none: %+v", len(got), got)
	}
}

// Scenario: A refused token for Status options
func TestARefusedTokenForStatusOptions(t *testing.T) {
	api := statusAPI(t)
	w := applied(newWorkDir(t, statusConfiguration).at(api))
	api.Fail(http.StatusUnauthorized, `{"message":"Bad credentials","status":"401"}`)
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	if !strings.Contains(flat(out), "token was refused") || !strings.Contains(flat(out), "Bad credentials") {
		t.Errorf("the plan's output doesn't say the token was refused and hold Bad credentials:\n%s", out)
	}
}

// Scenario: A missing permission for Status options
func TestAMissingPermissionForStatusOptions(t *testing.T) {
	api := statusAPI(t)
	w := newWorkDir(t, statusConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	api.FailWrites(http.StatusForbidden, `{"message":"Resource not accessible by integration","status":"403"}`)
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	for _, want := range []string{"permission was refused", "tunnel49", "Resource not accessible by integration"} {
		if !strings.Contains(flat(out), want) {
			t.Errorf("the apply's output doesn't hold %q:\n%s", want, out)
		}
	}
}
