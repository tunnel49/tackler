package githubprovider_test

import (
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: A setting changed outside Tackler is set back
func TestASettingChangedOutsideTacklerIsSetBack(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	api.SetRepoSettings("tunnel49/tackler", githubapi.RepoSettings{})
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=drift", "-var=token=read-token")

	proposed := w.proposed("drift")
	if len(proposed) != 1 || proposed[0].Address != "github_repository_settings.tackler" || !slices.Equal(proposed[0].Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %+v, want one in-place update of github_repository_settings.tackler", proposed)
	}
	if got := proposed[0].changed(); !slices.Equal(got, []string{"delete_branch_on_merge"}) {
		t.Errorf("the update changes %v, want delete_branch_on_merge only", got)
	}

	w.must("apply", "-input=false", "-var=token=write-token", "drift")

	onlyTheSetting(t, writes(api.Requests()[before:]), "tunnel49/tackler")
	if !api.RepoSettings("tunnel49/tackler").DeleteBranchOnMerge {
		t.Error("tunnel49/tackler has delete_branch_on_merge off after the apply, want on again")
	}
}
