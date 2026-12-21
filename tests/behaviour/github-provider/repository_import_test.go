package githubprovider_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// repositoryImport is a repository configuration with template loom-template and an import
// block taking weft into github_repository.weft.
var repositoryImport = repositoryFor("weft", "public", "loom-template") + `
import {
  to = github_repository.weft
  id = "weft"
}
`

// Scenario: A repository is imported with no change
func TestARepositoryIsImportedWithNoChange(t *testing.T) {
	api := repositoryAPI(t)
	api.SetRepository("tunnel49/weft", githubapi.Repository{Visibility: "public"})
	w := newWorkDir(t, repositoryImport).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")

	changes := w.changes("tfplan")
	if len(changes) != 1 || changes[0].Address != "github_repository.weft" ||
		changes[0].Change.Importing == nil || changes[0].Change.Importing.ID != "weft" ||
		!slices.Equal(changes[0].Change.Actions, []string{"update"}) || !slices.Equal(changes[0].changed(), []string{"template"}) {
		t.Fatalf("the plan proposes %+v, want only an import of weft into github_repository.weft and an update of template", changes)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	got := w.stateValues("github_repository.weft")
	if got["id"] != "weft" || got["name"] != "weft" || got["visibility"] != "public" || got["template"] != "loom-template" {
		t.Errorf("the state records github_repository.weft as %v, want id and name weft, public, template loom-template", got)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}

// Scenario: An import of a repository that can't be seen fails
func TestAnImportOfARepositoryThatCantBeSeenFails(t *testing.T) {
	api := repositoryAPI(t)
	w := newWorkDir(t, repositoryImport).at(api)
	w.must("init", "-input=false")
	out, code := w.tofu("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan with an import block exited 0, want a failure:\n%s", out)
	}
	said := strings.Join(strings.Fields(out), " ")
	if !strings.Contains(said, "tunnel49/weft") || !strings.Contains(said, "can't be seen") {
		t.Errorf("the plan's output doesn't name tunnel49/weft and say it can't be seen:\n%s", out)
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_repository.") {
		t.Errorf("the state lists %q, want no github_repository", state)
	}
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}
