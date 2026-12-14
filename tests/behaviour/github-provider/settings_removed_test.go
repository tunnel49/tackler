package githubprovider_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: Repository settings taken out are only forgotten
func TestRepositorySettingsTakenOutAreOnlyForgotten(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	head, _, _ := strings.Cut(settingsConfiguration, `resource "github_repository_settings"`)
	w.write(head)
	before := len(api.Requests())
	if out, code := w.tofu("apply", "-input=false", "-auto-approve", "-var=token=write-token"); code != 0 {
		t.Fatalf("the apply taking the settings out exited %d, want 0:\n%s", code, out)
	}
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if !api.RepoSettings("tunnel49/tackler").DeleteBranchOnMerge {
		t.Error("tunnel49/tackler has delete_branch_on_merge off, want it left on")
	}
	if state, _ := w.tofu("state", "list"); strings.Contains(state, "github_repository_settings.tackler") {
		t.Errorf("the state still holds github_repository_settings.tackler:\n%s", state)
	}
}

// Scenario: A new repository replaces the settings
func TestANewRepositoryReplacesTheSettings(t *testing.T) {
	api := settingsAPI(t)
	api.SetRepoSettings("tunnel49/loom", githubapi.RepoSettings{})
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	w.write(settingsFor("loom", true))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=move", "-var=token=read-token")
	proposed := w.proposed("move")
	if len(proposed) != 1 || proposed[0].Address != "github_repository_settings.tackler" || !slices.Equal(proposed[0].Change.Actions, []string{"delete", "create"}) {
		t.Fatalf("the plan proposes %+v, want one replacement of github_repository_settings.tackler", proposed)
	}
	if got, want := proposed[0].Change.ReplacePaths, [][]any{{"repository"}}; !reflect.DeepEqual(got, want) {
		t.Errorf("the replacement is forced by %v, want %v", got, want)
	}

	w.must("apply", "-input=false", "-var=token=write-token", "move")
	onlyTheSetting(t, writes(api.Requests()[before:]), "tunnel49/loom")
	if !api.RepoSettings("tunnel49/loom").DeleteBranchOnMerge || !api.RepoSettings("tunnel49/tackler").DeleteBranchOnMerge {
		t.Errorf("loom %+v, tackler %+v: want delete_branch_on_merge on in both", api.RepoSettings("tunnel49/loom"), api.RepoSettings("tunnel49/tackler"))
	}
}
