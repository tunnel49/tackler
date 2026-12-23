package githubprovider_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// onOffConfiguration is the spec's "on/off configuration": the settings configuration that also
// sets the wiki, the merge methods and auto-merge.
var onOffConfiguration = strings.Replace(settingsConfiguration, "  delete_branch_on_merge = true\n", `  delete_branch_on_merge = true
  has_wiki               = false
  allow_squash_merge     = true
  allow_merge_commit     = true
  allow_rebase_merge     = false
  allow_auto_merge       = true
`, 1)

// onOffSet are the settings the on/off configuration sets.
var onOffSet = githubapi.RepoSettings{DeleteBranchOnMerge: true, NoWiki: true, NoRebaseMerge: true, AutoMerge: true}

// Scenario: On/off settings are set with the other settings
func TestOnOffSettingsAreSetWithTheOtherSettings(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, onOffConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	if got := api.RepoSettings("tunnel49/tackler"); got != onOffSet {
		t.Errorf("tunnel49/tackler has %+v, want %+v", got, onOffSet)
	}
	onlyWrote(t, writes(api.Requests()), map[string]any{
		"delete_branch_on_merge": true, "has_wiki": false, "allow_squash_merge": true,
		"allow_merge_commit": true, "allow_rebase_merge": false, "allow_auto_merge": true,
	})
}

// Scenario: A wiki turned on outside Tackler is turned off again
func TestAWikiTurnedOnOutsideTacklerIsTurnedOffAgain(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, onOffConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	drifted := onOffSet
	drifted.NoWiki = false
	api.SetRepoSettings("tunnel49/tackler", drifted)
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=drift", "-var=token=read-token")
	w.updatesOnly("drift", "has_wiki")
	w.must("apply", "-input=false", "-var=token=write-token", "drift")

	onlyWrote(t, writes(api.Requests()[before:]), map[string]any{"has_wiki": false})
	if got := api.RepoSettings("tunnel49/tackler"); got != onOffSet {
		t.Errorf("tunnel49/tackler has %+v after the apply, want %+v again", got, onOffSet)
	}
}

// Scenario: On/off settings added to recorded settings plan alike with and without GitHub
func TestOnOffSettingsAddedToRecordedSettingsPlanAlikeWithAndWithoutGitHub(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	api.SetRepoSettings("tunnel49/tackler", onOffSet)
	w.write(onOffConfiguration)
	five := []string{"allow_auto_merge", "allow_merge_commit", "allow_rebase_merge", "allow_squash_merge", "has_wiki"}
	w.must("plan", "-input=false", "-refresh=false", "-out=from-state", "-var=token=none")
	w.updatesOnly("from-state", five...)
	w.must("plan", "-input=false", "-refresh=true", "-out=from-github", "-var=token=read-token")
	w.updatesOnly("from-github", five...)
}

// Scenario: Merge methods GitHub doesn't show are kept as recorded
func TestMergeMethodsGitHubDoesNotShowAreKeptAsRecorded(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, onOffConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	api.HideMergeSettings("tunnel49/tackler")
	if out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token"); code != 0 {
		t.Errorf("the plan exited %d, want 0 (no change):\n%s", code, out)
	}
}

// Scenario: On/off settings taken out of the configuration stay on GitHub
func TestOnOffSettingsTakenOutOfTheConfigurationStayOnGitHub(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, onOffConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	w.write(settingsConfiguration)
	before := len(api.Requests())
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if got := api.RepoSettings("tunnel49/tackler"); got != onOffSet {
		t.Errorf("tunnel49/tackler has %+v, want it left at %+v", got, onOffSet)
	}
}
