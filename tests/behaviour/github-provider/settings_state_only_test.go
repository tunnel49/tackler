package githubprovider_test

import (
	"slices"
	"testing"
)

// Scenario: Planning repository settings from the state alone makes no request
func TestPlanningRepositorySettingsFromTheStateAloneMakesNoRequest(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	w.write(settingsFor("tackler", false))
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=false", "-out=offline", "-var=token=none")
	if during := api.Requests()[before:]; len(during) != 0 {
		t.Errorf("the plan from the state alone sent %d requests, want none: %+v", len(during), during)
	}
	proposed := w.proposed("offline")
	if len(proposed) != 1 || proposed[0].Address != "github_repository_settings.tackler" || !slices.Equal(proposed[0].Change.Actions, []string{"update"}) {
		t.Errorf("the plan proposes %+v, want one in-place update of github_repository_settings.tackler", proposed)
	}
}
