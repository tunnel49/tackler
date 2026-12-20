// Behaviour test for how a sealed move of the state reaches Apply (change stage-state-move,
// openspec/changes/stage-state-move/specs/state-move/spec.md, scenario "Apply moves the state,
// then applies"; design.md Decision 5): `plan-id open` hands on the sealed move's objects.
package planid_test

import "testing"

// Scenario: Apply moves the state, then applies (the sealed move reaches Apply)
func TestAnOpenedPlansMoveOfTheState(t *testing.T) {
	from, to := "gs://example-state/2-project-factory/default.tfstate", "gs://t49-orgxyz/2-project-factory/default.tfstate"
	dir, id := resealed(t, func(r map[string]any) { r["move"] = map[string]any{"from": from, "to": to} })
	o := runOpenOf(t, open{}, dir, id)
	succeeded(t, o.Result)
	sameLines(t, "GITHUB_OUTPUT", o.Output, "stage=2-project-factory", "state-generation=1700000000000002", "modules=labels,repos", "untaint=", "imports=",
		"move-from="+from, "move-to="+to)
}
