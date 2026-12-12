package stage_test

// Unit tests of the plan comparison (design.md Decision 6), which the stage-apply scenarios of
// the requirements "Plans that propose the same changes agree", "Plans that propose different
// changes stop Apply" and "A difference is shown by name, never by value" rest on.

import (
	"fmt"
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

// Scenario: A plan can't be read
func TestMalformedPlanIsAnError(t *testing.T) {
	good := []byte(tofuplan.Plan{}.JSON())
	for name, pair := range map[string][2][]byte{
		"approved not JSON":   {[]byte("plan as text\n"), good},
		"new not JSON":        {good, []byte("plan as text\n")},
		"approved truncated":  {[]byte(`{"resource_changes": `), good},
		"new empty":           {good, nil},
		"text after the JSON": {good, append(append([]byte{}, good...), "Plan: 1 to add.\n"...)},
	} {
		if _, err := stage.ComparePlans(pair[0], pair[1]); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func wantDiffs(t *testing.T, got []stage.Difference, want ...stage.Difference) {
	t.Helper()
	if fmt.Sprintf("%+v", got) != fmt.Sprintf("%+v", want) {
		t.Errorf("differences:\n%+v\nwant:\n%+v", got, want)
	}
}

func weaveLabels() tofuplan.Change {
	return tofuplan.Change{Address: "google_folder.weave", Actions: []string{"update"},
		Before: map[string]any{"display_name": "Weave", "labels": map[string]any{}},
		After:  map[string]any{"display_name": "Weave", "labels": map[string]any{"team": "core"}}}
}

// Scenario: The live objects need a change the approver did not see
func TestAChangeOnlyInTheNewPlanDiffers(t *testing.T) {
	approved := tofuplan.Plan{Changes: []tofuplan.Change{folderUpdate("Units", "Business units")}}
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{folderUpdate("Units", "Business units"), weaveLabels()}}
	wantDiffs(t, compare(t, approved, fresh),
		stage.Difference{Object: "google_folder.weave", Approved: "none", New: "update", Attributes: []string{"labels"}})
}

// Scenario: The live objects no longer need a change the approver saw
func TestAChangeOnlyInTheApprovedPlanDiffers(t *testing.T) {
	approved := tofuplan.Plan{Changes: []tofuplan.Change{folderUpdate("Units", "Business units")}}
	wantDiffs(t, compare(t, approved, tofuplan.Plan{}),
		stage.Difference{Object: "google_folder.units", Approved: "update", New: "none", Attributes: []string{"display_name"}})
}
