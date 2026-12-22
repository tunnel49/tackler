package githubprovider_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// boardImport is a view configuration with only the board and an import block taking id into it.
func boardImport(id string) string {
	return viewsFor(boardView, `import {
  to = github_project_view.board
  id = "`+id+`"
}
`)
}

// refusedViewImport plans an import of id into the board and fails the test unless the plan
// fails with a message holding each of wants; it returns the requests it made.
func refusedViewImport(t *testing.T, id string, wants ...string) []githubapi.Request {
	t.Helper()
	api := viewAPI(t)
	w := newWorkDir(t, boardImport(id)).at(api)
	w.must("init", "-input=false")
	refusedViewPlan(t, w, wants...)
	return api.Requests()
}

// Scenario: A view is imported with no change
func TestAViewIsImportedWithNoChange(t *testing.T) {
	api := viewAPI(t)
	api.SetProjectView("tunnel49", 2, configuredBoard)
	w := newWorkDir(t, boardImport("2/2")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	changes := w.changes("tfplan")
	if len(changes) != 1 || changes[0].Address != board ||
		changes[0].Change.Importing == nil || changes[0].Change.Importing.ID != "2/2" ||
		!slices.Equal(changes[0].Change.Actions, []string{"no-op"}) {
		t.Fatalf("the plan proposes %+v, want only an import of 2/2 into %s", changes, board)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	want := map[string]any{
		"id": viewNamed(t, api, "Board").NodeID, "project": float64(2), "name": "Board", "layout": "board",
		"filter": "", "group_by": nil, "vertical_group_by": "Status",
	}
	if got := w.stateValues(board); !reflect.DeepEqual(got, want) {
		t.Errorf("the state records %s as %v, want %v", board, got, want)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
}

// Scenario: An import of a missing view fails
func TestAnImportOfAMissingViewFails(t *testing.T) {
	if got := writes(refusedViewImport(t, "2/7", "view 7", "project 2")); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
}

// Scenario: A view import id of another form fails
func TestAViewImportIDOfAnotherFormFails(t *testing.T) {
	for _, id := range []string{"Board", "2/Board"} {
		t.Run(strings.ReplaceAll(id, "/", " "), func(t *testing.T) {
			if got := refusedViewImport(t, id, "project's number", "view's number"); len(got) != 0 {
				t.Errorf("the fake GitHub API got %d requests, want none: %+v", len(got), got)
			}
		})
	}
}
