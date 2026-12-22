package githubprovider_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// linkImport is a link configuration with only tackler's link and an import block taking id
// into it.
func linkImport(id string) string {
	return linksFor(linkTackler, `import {
  to = github_project_repository.tackler
  id = "`+id+`"
}
`)
}

// refusedLinkImport plans an import of id into tackler's link and fails the test unless the plan
// fails with a message holding each of wants; it returns the requests it made.
func refusedLinkImport(t *testing.T, id string, wants ...string) []githubapi.Request {
	t.Helper()
	api := linkAPI(t)
	w := newWorkDir(t, linkImport(id)).at(api)
	w.must("init", "-input=false")
	refusedViewPlan(t, w, wants...)
	return api.Requests()
}

// Scenario: A link is imported with no change
func TestALinkIsImportedWithNoChange(t *testing.T) {
	api := linkAPI(t)
	api.LinkProjectRepository("tunnel49", 2, "tunnel49/tackler")
	w := newWorkDir(t, linkImport("2/tackler")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	changes := w.changes("tfplan")
	if len(changes) != 1 || changes[0].Address != tacklerLink ||
		changes[0].Change.Importing == nil || changes[0].Change.Importing.ID != "2/tackler" ||
		!slices.Equal(changes[0].Change.Actions, []string{"no-op"}) {
		t.Fatalf("the plan proposes %+v, want only an import of 2/tackler into %s", changes, tacklerLink)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	want := map[string]any{"id": api.RepositoryNodeID("tunnel49/tackler"), "project": float64(2), "repository": "tackler"}
	if got := w.stateValues(tacklerLink); !reflect.DeepEqual(got, want) {
		t.Errorf("the state records %s as %v, want %v", tacklerLink, got, want)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
}

// Scenario: An import of a missing link fails
func TestAnImportOfAMissingLinkFails(t *testing.T) {
	if got := writes(refusedLinkImport(t, "2/tackler", "tunnel49/tackler", "project 2", "nothing to import")); len(got) != 0 {
		t.Errorf("the writes %+v, want none", got)
	}
}

// Scenario: A link import id of another form fails
func TestALinkImportIDOfAnotherFormFails(t *testing.T) {
	for _, id := range []string{"tackler", "2/", "Weave/tackler", "2/tunnel49/tackler"} {
		t.Run(id, func(t *testing.T) {
			if got := refusedLinkImport(t, id, "the project's number and the repository's name"); len(got) != 0 {
				t.Errorf("the fake GitHub API got %d requests, want none: %+v", len(got), got)
			}
		})
	}
}
