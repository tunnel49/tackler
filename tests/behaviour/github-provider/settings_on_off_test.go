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
