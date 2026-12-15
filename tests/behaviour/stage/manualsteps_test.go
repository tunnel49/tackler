// Behaviour tests for the steps the Plan run hands on to the steps issue, one per scenario of the
// requirement "The run hands on stage 2's modules left out" in
// openspec/changes/manual-steps-issue/specs/plan-run/spec.md. The App fixtures of a valid run are
// apps_test.go's.
package behaviour_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// manualSteps is the file the run hands on.
const manualSteps = "manual-steps.json"

// stepsHandedOn reads the run's manual-steps.json as a list of objects.
func stepsHandedOn(t *testing.T, res inproc.Result) []map[string]string {
	t.Helper()
	data, err := os.ReadFile(res.Path(manualSteps))
	if err != nil {
		t.Fatalf("%s can't be read: %v", manualSteps, err)
	}
	var steps []map[string]string
	if err := json.Unmarshal(data, &steps); err != nil {
		t.Fatalf("%s is not a JSON list of objects: %v\n%s", manualSteps, err, data)
	}
	if steps == nil {
		t.Fatalf("%s holds %s, want a list", manualSteps, data)
	}
	return steps
}

// Scenario: Stage 2 planned with nothing left out
func TestStage2PlannedWithNothingLeftOut(t *testing.T) {
	res := startRun(t, planRun{})
	succeeded(t, res)
	if steps := stepsHandedOn(t, res); len(steps) != 0 {
		t.Errorf("%s lists %v, want []", manualSteps, steps)
	}
}
