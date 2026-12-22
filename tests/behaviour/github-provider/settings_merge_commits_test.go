package githubprovider_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// mergeCommitConfiguration is the spec's "merge commit configuration": the settings
// configuration whose squash and merge commits take the pull request's title and description.
var mergeCommitConfiguration = strings.Replace(settingsConfiguration, "  delete_branch_on_merge = true\n", `  delete_branch_on_merge = true
  squash_merge_commit_title   = "PR_TITLE"
  squash_merge_commit_message = "PR_BODY"
  merge_commit_title          = "PR_TITLE"
  merge_commit_message        = "PR_BODY"
`, 1)

// mergeCommitsFromPullRequest are the settings the merge commit configuration sets.
var mergeCommitsFromPullRequest = githubapi.RepoSettings{
	DeleteBranchOnMerge:    true,
	SquashMergeCommitTitle: "PR_TITLE", SquashMergeCommitMessage: "PR_BODY",
	MergeCommitTitle: "PR_TITLE", MergeCommitMessage: "PR_BODY",
}

// updatesOnly fails the test unless the saved plan's one proposed change updates
// github_repository_settings.tackler in place, changing only attributes (sorted).
func (w *workDir) updatesOnly(plan string, attributes ...string) {
	w.t.Helper()
	proposed := w.proposed(plan)
	if len(proposed) != 1 || proposed[0].Address != "github_repository_settings.tackler" || !slices.Equal(proposed[0].Change.Actions, []string{"update"}) {
		w.t.Fatalf("the plan %s proposes %+v, want one in-place update of github_repository_settings.tackler", plan, proposed)
	}
	if got := proposed[0].changed(); !slices.Equal(got, attributes) {
		w.t.Errorf("the plan %s changes %v, want %v only", plan, got, attributes)
	}
}

// Scenario: Merge commit settings are set with the other settings
func TestMergeCommitSettingsAreSetWithTheOtherSettings(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, mergeCommitConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	if got := api.RepoSettings("tunnel49/tackler"); got != mergeCommitsFromPullRequest {
		t.Errorf("tunnel49/tackler has %+v, want %+v", got, mergeCommitsFromPullRequest)
	}
	onlyWrote(t, writes(api.Requests()), map[string]any{
		"delete_branch_on_merge":    true,
		"squash_merge_commit_title": "PR_TITLE", "squash_merge_commit_message": "PR_BODY",
		"merge_commit_title": "PR_TITLE", "merge_commit_message": "PR_BODY",
	})
}

// Scenario: A message changed outside Tackler is set back with its title
func TestAMessageChangedOutsideTacklerIsSetBackWithItsTitle(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, mergeCommitConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	drifted := mergeCommitsFromPullRequest
	drifted.SquashMergeCommitMessage = "COMMIT_MESSAGES"
	api.SetRepoSettings("tunnel49/tackler", drifted)
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=drift", "-var=token=read-token")
	w.updatesOnly("drift", "squash_merge_commit_message")
	w.must("apply", "-input=false", "-var=token=write-token", "drift")

	onlyWrote(t, writes(api.Requests()[before:]), map[string]any{"squash_merge_commit_title": "PR_TITLE", "squash_merge_commit_message": "PR_BODY"})
	if got := api.RepoSettings("tunnel49/tackler"); got != mergeCommitsFromPullRequest {
		t.Errorf("tunnel49/tackler has %+v after the apply, want %+v again", got, mergeCommitsFromPullRequest)
	}
}

// Scenario: Merge commit settings added to recorded settings plan alike with and without GitHub
func TestMergeCommitSettingsAddedToRecordedSettingsPlanAlikeWithAndWithoutGitHub(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	api.SetRepoSettings("tunnel49/tackler", mergeCommitsFromPullRequest)
	w.write(mergeCommitConfiguration)
	four := []string{"merge_commit_message", "merge_commit_title", "squash_merge_commit_message", "squash_merge_commit_title"}
	w.must("plan", "-input=false", "-refresh=false", "-out=from-state", "-var=token=none")
	w.updatesOnly("from-state", four...)
	w.must("plan", "-input=false", "-refresh=true", "-out=from-github", "-var=token=read-token")
	w.updatesOnly("from-github", four...)
}

// Scenario: Merge commit settings GitHub doesn't show are kept as recorded
func TestMergeCommitSettingsGitHubDoesNotShowAreKeptAsRecorded(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, mergeCommitConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	api.HideMergeSettings("tunnel49/tackler")
	if out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token"); code != 0 {
		t.Errorf("the plan exited %d, want 0 (no change):\n%s", code, out)
	}
}

// Scenario: Merge commit settings taken out of the configuration stay on GitHub
func TestMergeCommitSettingsTakenOutOfTheConfigurationStayOnGitHub(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, mergeCommitConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	w.write(settingsConfiguration)
	before := len(api.Requests())
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if got := api.RepoSettings("tunnel49/tackler"); got != mergeCommitsFromPullRequest {
		t.Errorf("tunnel49/tackler has %+v, want it left at %+v", got, mergeCommitsFromPullRequest)
	}
}
