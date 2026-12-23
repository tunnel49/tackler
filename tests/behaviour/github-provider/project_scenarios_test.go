package githubprovider_test

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// flat is out with its runs of white space made one space, as a message tofu wraps reads.
func flat(out string) string { return strings.Join(strings.Fields(out), " ") }

// Scenario: A missing project is not created
func TestAMissingProjectIsNotCreated(t *testing.T) {
	api := projectAPI(t)
	w := newWorkDir(t, projectFor("9", "Weave")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	for _, want := range []string{"project 9", "tunnel49", "Not Found"} {
		if !strings.Contains(flat(out), want) {
			t.Errorf("the apply's output doesn't hold %q:\n%s", want, out)
		}
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_project") {
		t.Errorf("the state holds a github_project:\n%s", state)
	}
}

// Scenario: A matching project is left as it is
func TestAMatchingProjectIsLeftAsItIs(t *testing.T) {
	api := projectAPI(t)
	w := applied(newWorkDir(t, projectConfiguration).at(api))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
	if proposed := w.proposed("again"); len(proposed) != 0 {
		t.Errorf("the plan proposes %+v, want no change", proposed)
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
}

// Scenario: A project title changed outside Tackler is set back
func TestAProjectTitleChangedOutsideTacklerIsSetBack(t *testing.T) {
	api := projectAPI(t)
	w := applied(newWorkDir(t, projectConfiguration).at(api))
	api.SetProject("tunnel49", githubapi.Project{Number: 2, Title: "Loom", ShortDescription: weaveDescription})
	weave, _ := api.ProjectNumbered("tunnel49", 2)

	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=back", "-var=token=read-token")
	proposed := w.proposed("back")
	if len(proposed) != 1 || proposed[0].Address != "github_project.weave" || !slices.Equal(proposed[0].Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %+v, want one update in place of github_project.weave", proposed)
	}
	for k, after := range proposed[0].Change.After {
		if before := proposed[0].Change.Before[k]; !reflect.DeepEqual(before, after) && k != "title" {
			t.Errorf("the plan changes %s from %v to %v, want title changed only", k, before, after)
		}
	}
	w.must("apply", "-input=false", "-var=token=write-token", "back")
	onlyProjectFields(t, writes(api.Requests()[before:]), weave.NodeID, map[string]any{"title": "Weave"})
	if got, _ := api.ProjectNumbered("tunnel49", 2); got.Title != "Weave" {
		t.Errorf("project 2's title is %q, want Weave again", got.Title)
	}
}

// Scenario: Planning a project from the state alone makes no request
func TestPlanningAProjectFromTheStateAloneMakesNoRequest(t *testing.T) {
	api := projectAPI(t)
	w := applied(newWorkDir(t, projectConfiguration).at(api))
	w.write(projectFor("2", "Weft"))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=false", "-out=weft", "-var=token=none")
	proposed := w.proposed("weft")
	if len(proposed) != 1 || !slices.Equal(proposed[0].Change.Actions, []string{"update"}) {
		t.Errorf("the plan proposes %+v, want one update in place of github_project.weave", proposed)
	}
	if got := api.Requests()[before:]; len(got) != 0 {
		t.Errorf("the fake GitHub API got %d requests during the plan, want none: %+v", len(got), got)
	}
}

// Scenario: Other projects are left alone
func TestOtherProjectsAreLeftAlone(t *testing.T) {
	api := projectAPI(t)
	direction, _ := api.ProjectNumbered("tunnel49", 3)
	w := newWorkDir(t, projectConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-refresh=true", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
	for _, r := range api.Requests() {
		if strings.Contains(r.Body, direction.NodeID) || strings.HasSuffix(r.Path, "/projectsV2/3") {
			t.Errorf("the request %s %s %s names project 3", r.Method, r.Path, r.Body)
		}
	}
	if got, _ := api.ProjectNumbered("tunnel49", 3); got != direction {
		t.Errorf("project 3 is %+v, want it unchanged, %+v", got, direction)
	}
}

// Scenario: A project taken out is only forgotten
func TestAProjectTakenOutIsOnlyForgotten(t *testing.T) {
	api := projectAPI(t)
	w := applied(newWorkDir(t, projectConfiguration).at(api))
	head, _, _ := strings.Cut(projectConfiguration, `resource "github_project"`)
	w.write(head)
	before := len(api.Requests())
	if out, code := w.tofu("apply", "-input=false", "-auto-approve", "-var=token=write-token"); code != 0 {
		t.Fatalf("the apply taking the project out exited %d, want 0:\n%s", code, out)
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if got, ok := api.ProjectNumbered("tunnel49", 2); !ok || got.Title != "Weave" {
		t.Errorf("project 2 is %+v (found %v), want it kept with the title Weave", got, ok)
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_project.weave") {
		t.Errorf("the state still holds github_project.weave:\n%s", state)
	}
}

// projectImport is the project configuration with an import block taking id into
// github_project.weave.
func projectImport(id string) string {
	return projectConfiguration + `
import {
  to = github_project.weave
  id = "` + id + `"
}
`
}

// Scenario: A project is imported with no change
func TestAProjectIsImportedWithNoChange(t *testing.T) {
	api := projectAPI(t)
	api.SetProject("tunnel49", githubapi.Project{Number: 2, Title: "Weave", ShortDescription: weaveDescription})
	weave, _ := api.ProjectNumbered("tunnel49", 2)
	w := newWorkDir(t, projectImport("2")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	changes := w.changes("tfplan")
	if len(changes) != 1 || changes[0].Address != "github_project.weave" ||
		changes[0].Change.Importing == nil || changes[0].Change.Importing.ID != "2" ||
		!slices.Equal(changes[0].Change.Actions, []string{"no-op"}) {
		t.Fatalf("the plan proposes %+v, want only an import of 2 into github_project.weave", changes)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	want := map[string]any{"id": weave.NodeID, "number": float64(2), "title": "Weave", "short_description": weaveDescription}
	if got := w.stateValues("github_project.weave"); !reflect.DeepEqual(got, want) {
		t.Errorf("the state records github_project.weave as %v, want %v", got, want)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
}

// Scenario: An import of a missing project fails
func TestAnImportOfAMissingProjectFails(t *testing.T) {
	api := projectAPI(t)
	w := newWorkDir(t, strings.Replace(projectImport("9"), "number            = 2", "number            = 9", 1)).at(api)
	w.must("init", "-input=false")
	out, code := w.tofu("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	if !strings.Contains(flat(out), "project 9") || !strings.Contains(flat(out), "tunnel49") {
		t.Errorf("the plan's output doesn't name project 9 and tunnel49:\n%s", out)
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_project") {
		t.Errorf("the state holds a github_project:\n%s", state)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
}

// Scenario: An import id that isn't a number fails
func TestAnImportIDThatIsntANumberFails(t *testing.T) {
	api := projectAPI(t)
	w := newWorkDir(t, projectImport("Weave")).at(api)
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
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_project") {
		t.Errorf("the state holds a github_project:\n%s", state)
	}
}

// Scenario: A refused token for projects
func TestARefusedTokenForProjects(t *testing.T) {
	api := projectAPI(t)
	w := applied(newWorkDir(t, projectConfiguration).at(api))
	api.Fail(http.StatusUnauthorized, `{"message":"Bad credentials","documentation_url":"https://docs.github.com/rest","status":"401"}`)
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	if !strings.Contains(flat(out), "token was refused") || !strings.Contains(flat(out), "Bad credentials") {
		t.Errorf("the plan's output doesn't say the token was refused and hold Bad credentials:\n%s", out)
	}
}

// Scenario: A missing permission for projects
func TestAMissingPermissionForProjects(t *testing.T) {
	api := projectAPI(t)
	w := newWorkDir(t, projectConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	api.FailWrites(http.StatusForbidden, `{"message":"Resource not accessible by integration","documentation_url":"https://docs.github.com/rest","status":"403"}`)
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
