// Behaviour tests for Apply carrying out the sealed maintenance operations
// (openspec/changes/sealed-maintenance-operations, spec stage-apply), one per scenario, each
// named after it. They call stage.Main in-process with the fakes, as apply_test.go does; the
// operations come from OPERATIONS, as the Apply workflow passes plan-id open's output.
package behaviour_test

import (
	"strings"
	"testing"
)

// --- Requirement: Apply carries out the sealed operations ---

// Scenario: Malformed operations stop Apply
func TestMalformedOperationsStopApply(t *testing.T) {
	res := startApply(t, apply{env: map[string]string{"OPERATIONS": "untaint google_folder.f[local.name]"}})
	msg := applyStopped(t, res)
	if !strings.Contains(msg, "operation") {
		t.Errorf("message %q does not contain \"operation\"", msg)
	}
	noExternalCalls(t, res)
}
