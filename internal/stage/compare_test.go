package stage_test

// Unit tests of the plan comparison (design.md Decision 6), which the stage-apply scenarios of
// the requirements "Plans that propose the same changes agree", "Plans that propose different
// changes stop Apply" and "A difference is shown by name, never by value" rest on.

import (
	"fmt"
	"strings"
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

// Scenario: Another planned value
func TestAnotherPlannedValueDiffers(t *testing.T) {
	approved := tofuplan.Plan{Changes: []tofuplan.Change{folderUpdate("Units", "Business units")}}
	fresh := tofuplan.Plan{Changes: []tofuplan.Change{folderUpdate("Units", "Other units")}}
	wantDiffs(t, compare(t, approved, fresh),
		stage.Difference{Object: "google_folder.units", Approved: "update", New: "update", Attributes: []string{"display_name"}})
}

// Scenario: An attribute the code sets was changed outside Tackler
func TestAnAttributeChangedBackInTheNewPlanDiffers(t *testing.T) {
	approved := folderUpdate("Units", "Business units")
	approved.Before.(map[string]any)["labels"] = map[string]any{"team": "core"}
	approved.After.(map[string]any)["labels"] = map[string]any{"team": "core"}
	fresh := folderUpdate("Units", "Business units")
	fresh.Before.(map[string]any)["labels"] = map[string]any{"team": "other"}
	fresh.After.(map[string]any)["labels"] = map[string]any{"team": "core"}
	wantDiffs(t, compare(t, tofuplan.Plan{Changes: []tofuplan.Change{approved}}, tofuplan.Plan{Changes: []tofuplan.Change{fresh}}),
		stage.Difference{Object: "google_folder.units", Approved: "update", New: "update", Attributes: []string{"labels"}})
}

// Scenario: Changes outside Tackler to what the code doesn't set are ignored
func TestBeforeValuesThatNeitherPlanChangesDontCount(t *testing.T) {
	approved := folderUpdate("Units", "Business units")
	approved.Before.(map[string]any)["etag"] = "etag-state"
	approved.After.(map[string]any)["etag"] = "etag-state"
	fresh := folderUpdate("Old units", "Business units")
	fresh.Before.(map[string]any)["etag"] = "etag-live"
	fresh.After.(map[string]any)["etag"] = "etag-live"
	if d := compare(t, tofuplan.Plan{Changes: []tofuplan.Change{approved}}, tofuplan.Plan{Changes: []tofuplan.Change{fresh}}); len(d) != 0 {
		t.Errorf("differences: %+v", d)
	}
}

// Scenario: An empty map where the state had none is ignored
func TestNullEmptyObjectEmptyListAndAbsentAreAlike(t *testing.T) {
	for name, empty := range map[string]any{"null": nil, "empty object": map[string]any{}, "empty list": []any{}} {
		for _, inBefore := range []bool{true, false} {
			fresh := folderUpdate("Units", "Business units")
			fresh.After.(map[string]any)["labels"] = empty
			if inBefore {
				fresh.Before.(map[string]any)["labels"] = empty
			}
			approved := tofuplan.Plan{Changes: []tofuplan.Change{folderUpdate("Units", "Business units")}}
			if d := compare(t, approved, tofuplan.Plan{Changes: []tofuplan.Change{fresh}}); len(d) != 0 {
				t.Errorf("%s (before too: %t): differences: %+v", name, inBefore, d)
			}
		}
	}
}

func auditCreate(unknown map[string]any, after map[string]any) tofuplan.Change {
	return tofuplan.Change{Address: "google_folder.audit", Actions: []string{"create"}, After: after, AfterUnknown: unknown}
}

// Scenario: Values known only after apply agree
func TestValuesKnownOnlyAfterApply(t *testing.T) {
	known := map[string]any{"display_name": "Audit", "parent": "folders/1"}
	withID := map[string]any{"display_name": "Audit", "parent": "folders/1", "id": "folders/9"}
	unknownID := map[string]any{"id": true}
	plan := func(c tofuplan.Change) tofuplan.Plan { return tofuplan.Plan{Changes: []tofuplan.Change{c}} }

	if d := compare(t, plan(auditCreate(unknownID, known)), plan(auditCreate(unknownID, known))); len(d) != 0 {
		t.Errorf("both unknown: differences: %+v", d)
	}
	wantDiffs(t, compare(t, plan(auditCreate(unknownID, known)), plan(auditCreate(nil, withID))),
		stage.Difference{Object: "google_folder.audit", Approved: "create", New: "create", Attributes: []string{"id"}})
	// An unknown value hides what after holds below it.
	nested := map[string]any{"display_name": "Audit", "tags": map[string]any{"a": "x"}}
	other := map[string]any{"display_name": "Audit", "tags": map[string]any{"b": "y"}}
	if d := compare(t, plan(auditCreate(map[string]any{"tags": true}, nested)), plan(auditCreate(map[string]any{"tags": true}, other))); len(d) != 0 {
		t.Errorf("unknown hides after: differences: %+v", d)
	}
	// An attribute unknown in an update is changed, even when before and after hold the same.
	upd := func(unknown map[string]any) tofuplan.Plan {
		c := folderUpdate("Units", "Business units")
		c.Before.(map[string]any)["etag"] = "e1"
		c.After.(map[string]any)["etag"] = "e1"
		c.AfterUnknown = unknown
		return tofuplan.Plan{Changes: []tofuplan.Change{c}}
	}
	wantDiffs(t, compare(t, upd(nil), upd(map[string]any{"etag": true})),
		stage.Difference{Object: "google_folder.units", Approved: "update", New: "update", Attributes: []string{"etag"}})
	if d := compare(t, upd(map[string]any{"etag": true}), upd(map[string]any{"etag": true})); len(d) != 0 {
		t.Errorf("unknown in both updates: differences: %+v", d)
	}
}

func one(c tofuplan.Change) tofuplan.Plan { return tofuplan.Plan{Changes: []tofuplan.Change{c}} }

// Scenario: Another action on the same object
func TestActionsAreNamedAndCompared(t *testing.T) {
	with := func(actions ...string) tofuplan.Change {
		c := folderUpdate("Units", "Business units")
		c.Actions = actions
		return c
	}
	wantDiffs(t, compare(t, one(with("update")), one(with("delete", "create"))),
		stage.Difference{Object: "google_folder.units", Approved: "update", New: "replace"})
	wantDiffs(t, compare(t, one(with("delete", "create")), one(with("create", "delete"))),
		stage.Difference{Object: "google_folder.units", Approved: "replace", New: "replace"})
	created := tofuplan.Change{Address: "google_folder.units", Actions: []string{"create"}, After: map[string]any{"display_name": "Units"}}
	deleted := tofuplan.Change{Address: "google_folder.units", Actions: []string{"delete"}, Before: map[string]any{"display_name": "Units"}}
	forgot := tofuplan.Change{Address: "google_folder.units", Actions: []string{"forget"}, Before: map[string]any{"display_name": "Units"}}
	wantDiffs(t, compare(t, one(created), one(deleted)),
		stage.Difference{Object: "google_folder.units", Approved: "create", New: "delete", Attributes: []string{"display_name"}})
	wantDiffs(t, compare(t, one(deleted), one(forgot)),
		stage.Difference{Object: "google_folder.units", Approved: "delete", New: "forget"})
	if d := compare(t, one(deleted), one(deleted)); len(d) != 0 {
		t.Errorf("same delete: %+v", d)
	}
}

// Scenario: Another action on the same object
func TestImportsAndMovesAreChanges(t *testing.T) {
	same := map[string]any{"display_name": "Units"}
	imported := func(id string) tofuplan.Change {
		return tofuplan.Change{Address: "google_folder.units", Actions: []string{"no-op"}, Before: same, After: same,
			Importing: &tofuplan.Importing{ID: id}}
	}
	moved := func(from string) tofuplan.Change {
		return tofuplan.Change{Address: "google_folder.units", Actions: []string{"no-op"}, Before: same, After: same, PreviousAddress: from}
	}
	unchanged := tofuplan.Change{Address: "google_folder.units", Actions: []string{"no-op"}, Before: same, After: same}
	wantDiffs(t, compare(t, one(imported("folders/1")), one(unchanged)),
		stage.Difference{Object: "google_folder.units", Approved: "import", New: "none"})
	wantDiffs(t, compare(t, one(imported("folders/1")), one(imported("folders/2"))),
		stage.Difference{Object: "google_folder.units", Approved: "import", New: "import"})
	wantDiffs(t, compare(t, one(unchanged), one(moved("google_folder.old"))),
		stage.Difference{Object: "google_folder.units", Approved: "none", New: "move"})
	wantDiffs(t, compare(t, one(moved("google_folder.a")), one(moved("google_folder.b"))),
		stage.Difference{Object: "google_folder.units", Approved: "move", New: "move"})
	for _, p := range []tofuplan.Change{imported("folders/1"), moved("google_folder.a")} {
		if d := compare(t, one(p), one(p)); len(d) != 0 {
			t.Errorf("same: %+v", d)
		}
	}
	both := folderUpdate("Units", "Business units")
	both.Importing = &tofuplan.Importing{ID: "folders/1"}
	both.PreviousAddress = "google_folder.old"
	wantDiffs(t, compare(t, one(both), tofuplan.Plan{}),
		stage.Difference{Object: "google_folder.units", Approved: "import+move+update", New: "none", Attributes: []string{"display_name"}})
}

// Scenario: The live objects need a change the approver did not see
func TestADeposedObjectIsAChangeOfItsOwn(t *testing.T) {
	deposed := tofuplan.Change{Address: "google_folder.units", Deposed: "00000001", Actions: []string{"delete"},
		Before: map[string]any{"display_name": "Units"}}
	upd := folderUpdate("Units", "Business units")
	wantDiffs(t, compare(t, one(upd), tofuplan.Plan{Changes: []tofuplan.Change{upd, deposed}}),
		stage.Difference{Object: "google_folder.units (deposed 00000001)", Approved: "none", New: "delete", Attributes: []string{"display_name"}})
}

// Scenario: Changes outside Tackler to what the code doesn't set are ignored
func TestDataSourcesReadsAndNoOpsAreIgnored(t *testing.T) {
	data := tofuplan.Change{Address: "data.google_project.seed", Actions: []string{"read"},
		After: map[string]any{"number": "1"}}
	dataUpdate := tofuplan.Change{Address: "data.google_project.other", Actions: []string{"update"},
		Before: map[string]any{"number": "1"}, After: map[string]any{"number": "2"}}
	noop := tofuplan.Change{Address: "google_folder.weave", Actions: []string{"no-op"},
		Before: map[string]any{"labels": map[string]any{"a": "1"}}, After: map[string]any{"labels": map[string]any{"a": "1"}}}
	read := tofuplan.Change{Address: "google_folder.read", Actions: []string{"read"}, After: map[string]any{"x": "1"}}
	upd := folderUpdate("Units", "Business units")
	if d := compare(t, one(upd), tofuplan.Plan{Changes: []tofuplan.Change{upd, data, dataUpdate, noop, read}}); len(d) != 0 {
		t.Errorf("differences: %+v", d)
	}
}

// Scenario: Another output change
func TestOutputsAreCompared(t *testing.T) {
	out := func(o map[string]tofuplan.Output) tofuplan.Plan {
		return tofuplan.Plan{Changes: []tofuplan.Change{folderUpdate("Units", "Business units")}, Outputs: o}
	}
	upd := func(after any) tofuplan.Output {
		return tofuplan.Output{Actions: []string{"update"}, Before: "folders/1", After: after}
	}
	noop := tofuplan.Output{Actions: []string{"no-op"}, Before: "folders/1", After: "folders/1"}
	wantDiffs(t, compare(t, out(nil), out(map[string]tofuplan.Output{"folders": upd("folders/2")})),
		stage.Difference{Object: "output folders", Approved: "none", New: "update"})
	wantDiffs(t, compare(t, out(map[string]tofuplan.Output{"folders": upd("folders/2")}), out(map[string]tofuplan.Output{"folders": upd("folders/3")})),
		stage.Difference{Object: "output folders", Approved: "update", New: "update"})
	created := tofuplan.Output{Actions: []string{"create"}, After: "folders/2"}
	wantDiffs(t, compare(t, out(map[string]tofuplan.Output{"folders": upd("folders/2")}), out(map[string]tofuplan.Output{"folders": created})),
		stage.Difference{Object: "output folders", Approved: "update", New: "create"})
	for name, o := range map[string]tofuplan.Output{
		"same":      upd(map[string]any{"a": "folders/2", "b": []any{}}),
		"unknown":   {Actions: []string{"update"}, Before: "x", AfterUnknown: true},
		"sensitive": {Actions: []string{"update"}, Before: "x", After: "y", Sensitive: true},
	} {
		if d := compare(t, out(map[string]tofuplan.Output{name: o}), out(map[string]tofuplan.Output{name: o, "other": noop})); len(d) != 0 {
			t.Errorf("%s: differences: %+v", name, d)
		}
	}
	wantDiffs(t, compare(t, out(map[string]tofuplan.Output{"folders": {Actions: []string{"update"}, Before: "x", AfterUnknown: true}}),
		out(map[string]tofuplan.Output{"folders": upd("x")})),
		stage.Difference{Object: "output folders", Approved: "update", New: "update"})
	wantDiffs(t, compare(t, out(map[string]tofuplan.Output{"secret": {Actions: []string{"update"}, Before: "x", After: "y", Sensitive: true}}),
		out(map[string]tofuplan.Output{"secret": {Actions: []string{"update"}, Before: "x", After: "z", Sensitive: true}})),
		stage.Difference{Object: "output secret", Approved: "update", New: "update"})
}

// Scenario: No value is shown
func TestDifferencesNameTopLevelAttributesOnlyAndNoValue(t *testing.T) {
	approved := folderUpdate("Units", "value-approved")
	fresh := folderUpdate("Units", "value-live")
	fresh.After.(map[string]any)["labels"] = map[string]any{"key-live": "label-live"}
	fresh.After.(map[string]any)["rules"] = []any{map[string]any{"deep-key": "deep-live"}}
	d := compare(t, one(approved), tofuplan.Plan{Changes: []tofuplan.Change{fresh},
		Outputs: map[string]tofuplan.Output{"folders": {Actions: []string{"update"}, Before: "a", After: "output-live"}}})
	wantDiffs(t, d,
		stage.Difference{Object: "google_folder.units", Approved: "update", New: "update", Attributes: []string{"display_name", "labels", "rules"}},
		stage.Difference{Object: "output folders", Approved: "none", New: "update"})
	for _, v := range []string{"value-approved", "value-live", "key-live", "label-live", "deep-key", "deep-live", "output-live"} {
		if strings.Contains(fmt.Sprintf("%#v", d), v) {
			t.Errorf("a difference holds %s: %#v", v, d)
		}
	}
}

// Scenario: The run page lists the differences
func TestDifferencesListObjectsByAddressThenOutputsByName(t *testing.T) {
	c := func(addr string) tofuplan.Change {
		return tofuplan.Change{Address: addr, Actions: []string{"create"}}
	}
	o := tofuplan.Output{Actions: []string{"create"}, After: "x"}
	d := compare(t, tofuplan.Plan{}, tofuplan.Plan{
		Changes: []tofuplan.Change{c("random_id.z"), c("google_folder.a"), c("module.m.google_folder.b")},
		Outputs: map[string]tofuplan.Output{"b": o, "a": o}})
	var got []string
	for _, x := range d {
		got = append(got, x.Object)
	}
	if want := "google_folder.a,module.m.google_folder.b,random_id.z,output a,output b"; strings.Join(got, ",") != want {
		t.Errorf("order %v, want %s", got, want)
	}
}
