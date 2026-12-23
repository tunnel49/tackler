package githubprovider_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

const (
	byType = "github_project_view.by_type"
	board  = "github_project_view.board"

	byTypeView = `resource "github_project_view" "by_type" {
  project  = 2
  name     = "By type"
  layout   = "table"
  filter   = "is:open"
  group_by = "Type"
}
`
	boardView = `resource "github_project_view" "board" {
  project           = 2
  name              = "Board"
  layout            = "board"
  vertical_group_by = "Status"
}
`
)

// viewConfiguration is the spec's "view configuration".
var viewConfiguration = viewsFor(byTypeView, boardView)

// viewsFor is a view configuration with only the given resources.
func viewsFor(resources ...string) string {
	head, _, _ := strings.Cut(labelConfiguration, `resource "github_label"`)
	return head + strings.Join(resources, "\n")
}

// configuredBoard is boardView as GitHub has it, without the IDs GitHub gives it.
var configuredBoard = githubapi.ProjectView{Name: "Board", Layout: "board", VerticalGroupBy: "Status"}

// viewAPI is projectAPI's fake with the fields and the view of the spec's scenarios about views
// on project 2.
func viewAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := projectAPI(t)
	api.SetProjectField("tunnel49", 2, githubapi.ProjectField{Name: "Status", Options: []githubapi.ProjectOption{{Name: "Todo", Color: "BLUE"}}})
	api.SetProjectField("tunnel49", 2, githubapi.ProjectField{Name: "Priority", Options: []githubapi.ProjectOption{{Name: "High", Color: "RED"}}})
	api.SetProjectField("tunnel49", 2, githubapi.ProjectField{Name: "Type", DataType: "issue_type"})
	api.SetProjectView("tunnel49", 2, githubapi.ProjectView{Name: "View 1", Layout: "table"})
	return api
}

// viewNamed is project 2's one view called name; none or several fail the test.
func viewNamed(t *testing.T, api *githubapi.Server, name string) githubapi.ProjectView {
	t.Helper()
	views := api.ProjectViews("tunnel49", 2)
	named := slices.DeleteFunc(slices.Clone(views), func(v githubapi.ProjectView) bool { return v.Name != name })
	if len(named) != 1 {
		t.Fatalf("project 2 has the views %+v, want one called %s", views, name)
	}
	return named[0]
}

// viewID is the state's id of project 2's view v: the project's number and the view's.
func viewID(v githubapi.ProjectView) string { return fmt.Sprintf("2/%d", v.Number) }

// viewIs fails the test unless project 2's view of want's name has want's settings.
func viewIs(t *testing.T, api *githubapi.Server, want githubapi.ProjectView) {
	t.Helper()
	got := viewNamed(t, api, want.Name)
	got.NodeID, got.Number = "", 0
	if got != want {
		t.Errorf("project 2 has the view %+v, want %+v", got, want)
	}
}

// Scenario: Missing views are created
func TestMissingViewsAreCreated(t *testing.T) {
	api := viewAPI(t)
	first := viewNamed(t, api, "View 1")
	w := applied(newWorkDir(t, viewConfiguration).at(api))

	viewIs(t, api, githubapi.ProjectView{Name: "By type", Layout: "table", Filter: "is:open", GroupBy: "Type"})
	viewIs(t, api, configuredBoard)
	for address, name := range map[string]string{byType: "By type", board: "Board"} {
		if id, want := w.stateValues(address)["id"], viewID(viewNamed(t, api, name)); id != want {
			t.Errorf("the state's id of %s is %v, want the project's and the view's number, %s", address, id, want)
		}
	}
	if written := writes(api.Requests()); len(written) != 2 {
		t.Errorf("%d writes, want two, one for each view: %+v", len(written), written)
	}
	if now := viewNamed(t, api, "View 1"); now != first {
		t.Errorf("View 1 is %+v, want it unchanged, %+v", now, first)
	}
}

// refusedViews plans configuration, applies the plan, and fails the test unless the apply fails
// with a message holding each of wants, writes nothing and leaves no view in the state.
func refusedViews(t *testing.T, api *githubapi.Server, configuration string, wants ...string) {
	t.Helper()
	w := newWorkDir(t, configuration).at(api)
	refusedStatusApply(t, w, api, func() {}, wants...)
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_project_view") {
		t.Errorf("the state holds a github_project_view:\n%s", state)
	}
}

// Scenario: A view of the same name is not doubled
func TestAViewOfTheSameNameIsNotDoubled(t *testing.T) {
	api := viewAPI(t)
	api.SetProjectView("tunnel49", 2, configuredBoard)
	refusedViews(t, api, viewsFor(boardView), "Board", "2/2")
}

// Scenario: A missing project gets no view
func TestAMissingProjectGetsNoView(t *testing.T) {
	refusedViews(t, viewAPI(t), viewsFor(strings.Replace(boardView, "= 2", "= 9", 1)),
		"project 9", "tunnel49", "Could not resolve to a ProjectV2 with the number 9.")
}

// Scenario: A field the project doesn't have makes no view
func TestAFieldTheProjectDoesntHaveMakesNoView(t *testing.T) {
	refusedViews(t, viewAPI(t), viewsFor(strings.Replace(byTypeView, `"Type"`, `"Kind"`, 1)),
		"Kind", "Title, Status, Priority, Type")
}

// Scenario: Columns belong to a board only
func TestColumnsBelongToABoardOnly(t *testing.T) {
	for name, configuration := range map[string]string{
		"a board without":  viewsFor(strings.Replace(boardView, `vertical_group_by = "Status"`, "", 1)),
		"a table with one": viewsFor(strings.Replace(byTypeView, "group_by =", `vertical_group_by = "Status"`+"\n  group_by =", 1)),
	} {
		t.Run(name, func(t *testing.T) {
			api := viewAPI(t)
			w := newWorkDir(t, configuration).at(api)
			w.must("init", "-input=false")
			out, code := w.tofu("plan", "-input=false", "-var=token=read-token")
			if code == 0 || !strings.Contains(flat(out), "vertical_group_by") {
				t.Errorf("the plan exited %d, want a failure naming vertical_group_by:\n%s", code, out)
			}
			if got := api.Requests(); len(got) != 0 {
				t.Errorf("the fake GitHub API got %d requests, want none: %+v", len(got), got)
			}
		})
	}
}
