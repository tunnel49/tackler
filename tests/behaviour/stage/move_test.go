// Behaviour tests for the state-move spec (openspec/changes/stage-state-move/specs/state-move/
// spec.md), one per scenario: a stage names its state place in tofu/<stage>/state-place.json,
// Plan seals a move of its state from the old place, and Apply copies the state before it plans.
// They call stage.Main in-process with the in-process fake gcloud and tofu.
package behaviour_test

import (
	"testing"
)

// The spec's example: stage 2-project-factory moves to the bucket labelled iac-stage-state.
const (
	pfStage   = "2-project-factory"
	pfDir     = "tofu/2-project-factory"
	placeFile = "tofu/2-project-factory/state-place.json"
	movePlace = `{"bucket": "iac-stage-state", "prefix": "2-project-factory", "accounts": "iac-pf",
 "from": {"bucket": "state", "prefix": "2-project-factory", "accounts": "tackler-project-factory"}}
`
)

// --- Requirement: A stage names its state place ---

// Scenario: A malformed place stops the plan before any call
func TestAMalformedPlaceStopsThePlanBeforeAnyCall(t *testing.T) {
	res := start(t, run{
		args:  []string{"plan", pfStage},
		dirs:  []string{pfDir},
		files: map[string]string{placeFile: `{"bucket": "iac-stage-state", "accounts": "iac-pf"}`},
	})
	msg := stopped(t, res, pfDir+"/plan.tfplan")
	mentions(t, msg, placeFile)
	if len(res.Calls) != 0 {
		t.Errorf("programs were called:\n%s", callList(res))
	}
}

// Scenario: A malformed place stops the plan before any call (the same stop in Apply)
func TestAMalformedPlaceStopsApplyBeforeAnyCall(t *testing.T) {
	res := startApply(t, apply{files: map[string]string{stageDir + "/state-place.json": `{"bucket": "iac-org-state", "prefix": "1-resman", "accounts": "iac-org", "extra": 1}`}})
	msg := applyStopped(t, res)
	mentions(t, msg, stageDir+"/state-place.json")
	if len(res.Calls) != 0 {
		t.Errorf("programs were called:\n%s", callList(res))
	}
}
