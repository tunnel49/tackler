package githubprovider_test

import (
	"slices"
	"strings"
	"testing"
)

// Scenario: A label already gone is deleted without error
func TestALabelAlreadyGoneIsDeletedWithoutError(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	api.DeleteLabel("tunnel49/tackler", "tackler:smoke")
	withoutSmoke, _, found := strings.Cut(labelConfiguration, `resource "github_label" "smoke"`)
	if !found {
		t.Fatal("the label configuration holds no github_label.smoke to take out")
	}
	w.write(withoutSmoke)
	w.must("plan", "-input=false", "-refresh=false", "-out=removal", "-var=token=read-token")
	proposed := w.proposed("removal")
	if len(proposed) != 1 || proposed[0].Address != "github_label.smoke" || !slices.Equal(proposed[0].Change.Actions, []string{"delete"}) {
		t.Fatalf("the plan proposes %+v, want to delete github_label.smoke", proposed)
	}

	if out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "removal"); code != 0 {
		t.Fatalf("the apply deleting a label already gone exited %d, want 0:\n%s", code, out)
	}
	if state := w.must("state", "list"); strings.Contains(state, "github_label.smoke") {
		t.Errorf("the state still holds github_label.smoke:\n%s", state)
	}
}
