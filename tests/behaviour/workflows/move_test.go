// Behaviour test for how a sealed move of the state reaches `stage apply` in the Apply workflow
// (change stage-state-move, scenario "Apply moves the state, then applies"; design.md Decision
// 5). The workflow is read as text, with the line reader in lines_test.go.
package workflows_test

import "testing"

// Scenario: Apply moves the state, then applies (the sealed move reaches stage apply)
func TestApplyIsToldTheSealedMoveByTheOpenedPlan(t *testing.T) {
	_, lines := read(t, applyWorkflow)
	ss := steps(lines)
	open := stepRunning(t, ss, "plan-id open")
	apply := stepRunning(t, ss, "stage apply")
	if open < 0 || apply < 0 {
		t.FailNow()
	}
	for setting, output := range map[string]string{"MOVE_FROM": "move-from", "MOVE_TO": "move-to"} {
		want := "${{ steps." + id(t, ss[open]) + ".outputs." + output + " }}"
		if v := ss[apply].entries("env")[setting]; expr(v) != want {
			t.Errorf("line %d: the step that runs stage apply gets %s %q, want %s through env", ss[apply].start, setting, v, want)
		}
	}
	noExpressionInRun(t, ss)
}
