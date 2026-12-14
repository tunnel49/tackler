// Behaviour tests for the Plan run's maintenance operations (openspec/changes/
// sealed-maintenance-operations, specs plan-run and stage-plan), one per scenario, each named
// after it. They call stage.Main in-process with the fakes, as planrun_test.go does; the
// operations come from OPERATIONS_STAGE and OPERATIONS, as the Plan workflow passes them.
package behaviour_test

import (
	"strings"
	"testing"
)

// withOperations is a valid run's settings plus the operations of stage.
func withOperations(stage, ops string) map[string]string {
	return map[string]string{"OPERATIONS_STAGE": stage, "OPERATIONS": ops}
}

// --- Requirement: Maintenance operations are read and checked before anything is called ---

// Scenario: Operations without a stage
func TestOperationsWithoutAStage(t *testing.T) {
	cases := map[string]planRun{
		"no stage":      {env: map[string]string{"OPERATIONS": "untaint google_folder.units"}},
		"no operations": {env: withOperations("1-resman", "")},
		"unknown stage": {env: withOperations("3-other", "untaint google_folder.units")},
	}
	for name, r := range cases {
		t.Run(name, func(t *testing.T) {
			res := startRun(t, r)
			msg := runStopped(t, res)
			if !strings.Contains(msg, "OPERATIONS_STAGE") && !strings.Contains(msg, "OPERATIONS") {
				t.Errorf("message %q names neither OPERATIONS_STAGE nor OPERATIONS", msg)
			}
			noExternalCalls(t, res)
		})
	}
}
