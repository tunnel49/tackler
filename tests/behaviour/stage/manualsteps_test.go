// Behaviour tests for the steps the Plan run hands on to the steps issue, one per scenario of the
// requirement "The run hands on stage 2's modules left out" in
// openspec/changes/archive/2026-12-15-manual-steps-issue/specs/plan-run/spec.md. The App fixtures of a valid run are
// apps_test.go's.
package behaviour_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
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

// Scenario: Stage 2 planned with a module left out
func TestStage2PlannedWithAModuleLeftOut(t *testing.T) {
	res := startRun(t, planRun{changes: workloads.name, show: labelsOnly, remove: []string{noPlanningClientID}})
	succeeded(t, res)
	steps := stepsHandedOn(t, res)
	if len(steps) != 1 || steps[0]["module"] != "planning" {
		t.Fatalf("%s lists %v, want one object for planning", manualSteps, steps)
	}
	lines, _ := leftOutLines(t, res.Summary)
	if want := "- `planning`: " + steps[0]["reason"]; moduleLine(lines, "planning") != want {
		t.Errorf("the reason handed on is %q; the run page's line is %q", steps[0]["reason"], moduleLine(lines, "planning"))
	}
	if steps[0]["reason"] == "" {
		t.Error("the reason handed on is empty")
	}
}

// Scenario: Stage 2 not reached
func TestStage2NotReached(t *testing.T) {
	res := startRun(t, planRun{changes: factory.name, files: map[string]string{manualSteps: "[]\n"}})
	succeeded(t, res)
	if res.Exists(manualSteps) {
		t.Errorf("%s is left", manualSteps)
	}
}

// Scenario: A stopped run leaves no steps
func TestAStoppedRunLeavesNoSteps(t *testing.T) {
	fails := fakecli.Prefix(fakecli.Answer{Stderr: "Error: plan\n", Exit: 1}, "tofu", "plan").In(workloads.dir())
	res := startRun(t, planRun{answers: []fakecli.Rule{fails}, files: map[string]string{manualSteps: "[]\n"}})
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1 (stopped)\nstderr:\n%s", res.Code, res.Stderr)
	}
	if res.Exists(manualSteps) {
		t.Errorf("%s is left", manualSteps)
	}
}
