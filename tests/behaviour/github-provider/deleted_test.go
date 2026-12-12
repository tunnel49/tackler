package githubprovider_test

import (
	"slices"
	"testing"
)

// Scenario: A label deleted outside Tackler is created again
func TestALabelDeletedOutsideTacklerIsCreatedAgain(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	api.DeleteLabel("tunnel49/tackler", "tackler:smoke")
	w.must("plan", "-input=false", "-refresh=true", "-out=drift", "-var=token=read-token")

	proposed := w.proposed("drift")
	if len(proposed) != 1 || proposed[0].Address != "github_label.smoke" || !slices.Equal(proposed[0].Change.Actions, []string{"create"}) {
		t.Fatalf("the plan proposes %+v, want to create github_label.smoke", proposed)
	}
}
