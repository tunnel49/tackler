package stage_test

// Unit tests of the plan comparison (design.md Decision 6), which the stage-apply scenarios of
// the requirements "Plans that propose the same changes agree", "Plans that propose different
// changes stop Apply" and "A difference is shown by name, never by value" rest on.

import (
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

func compare(t *testing.T, approved, fresh tofuplan.Plan) []stage.Difference {
	t.Helper()
	diffs, err := stage.ComparePlans([]byte(approved.JSON()), []byte(fresh.JSON()))
	if err != nil {
		t.Fatalf("ComparePlans: %v", err)
	}
	return diffs
}

func folderUpdate(from, to string) tofuplan.Change {
	return tofuplan.Change{Address: "google_folder.units", Actions: []string{"update"},
		Before: map[string]any{"display_name": from, "parent": "folders/1"},
		After:  map[string]any{"display_name": to, "parent": "folders/1"}}
}

// Scenario: Plans that agree are applied
func TestIdenticalPlansAgree(t *testing.T) {
	p := tofuplan.Plan{Changes: []tofuplan.Change{folderUpdate("Units", "Business units")}}
	if d := compare(t, p, p); len(d) != 0 {
		t.Errorf("differences: %+v", d)
	}
}
