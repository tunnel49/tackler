// Behaviour tests for the Plan run's maintenance operations (openspec/changes/
// sealed-maintenance-operations, specs plan-run and stage-plan), one per scenario, each named
// after it. They call stage.Main in-process with the fakes, as planrun_test.go does; the
// operations come from OPERATIONS_STAGE and OPERATIONS, as the Plan workflow passes them.
package behaviour_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// withOperations is a valid run's settings plus the operations of stage.
func withOperations(stage, ops string) map[string]string {
	return map[string]string{"OPERATIONS_STAGE": stage, "OPERATIONS": ops}
}

// stateOf is a state holding the given resources, "!" after an address marking it tainted.
func stateOf(addresses ...string) *tofuplan.State {
	s := &tofuplan.State{Resources: []tofuplan.Resource{}}
	for _, a := range addresses {
		address, tainted := strings.CutSuffix(a, "!")
		s.Resources = append(s.Resources, tofuplan.Resource{Address: address, Tainted: tainted})
	}
	return s
}

// withoutOperations answers `tofu show -json plan.tfplan` in stage s's own directory: the
// stage's plan without the operations, made against prior.
func withoutOperations(s roStage, prior *tofuplan.State, changes ...tofuplan.Change) fakecli.Rule {
	p := tofuplan.Plan{Prior: prior, Changes: changes}
	return fakecli.Exact(fakecli.Answer{Stdout: p.JSON()}, "tofu", "show", "-json", "plan.tfplan").In(s.dir())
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

// Scenario: A malformed operation
func TestAMalformedOperationStopsTheRun(t *testing.T) {
	for _, op := range []string{
		"taint google_folder.units", "untaint", "untaint google_folder.units extra",
		"import google_folder.units", "forget google_folder.f[local.name]", "move google_folder.a",
		"untaint -lock=false", "import google_folder.units -folders/1", `import google_folder.units folders/"1"`,
	} {
		t.Run(op, func(t *testing.T) {
			res := startRun(t, planRun{env: withOperations("1-resman", op)})
			msg := runStopped(t, res)
			if !strings.Contains(msg, "operation") || !strings.Contains(msg, strconv.Quote(op)) {
				t.Errorf("message %q does not contain \"operation\" and %s", msg, strconv.Quote(op))
			}
			noExternalCalls(t, res)
		})
	}
}

// --- Requirement: Operations are sealed only for a stage the run reaches with nothing before it to apply ---

// Scenario: An earlier stage has changes
func TestAnEarlierStageHasChanges(t *testing.T) {
	res := startRun(t, planRun{changes: resman.name, init: &initFiles{},
		env: withOperations("2-workloads", "untaint google_cloud_run_v2_service.tackler")})
	msg := runStopped(t, res)
	for _, want := range []string{"stage 1-resman has changes", "the operations for stage 2-workloads were not sealed", "apply stage 1-resman first"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message %q does not contain %q", msg, want)
		}
	}
	notReached(t, res, workloads)
	if res.Exists(sealed) {
		t.Errorf("%s/ left behind", sealed)
	}
}

// --- Requirement: Each operation is checked against the stage's state and code before it is planned ---

// Scenario: Untaint of an object not in the state or not tainted
func TestUntaintOfAnObjectNotInTheStateOrNotTainted(t *testing.T) {
	for want, prior := range map[string]*tofuplan.State{
		"is not in the state of stage 1-resman": stateOf("google_folder.audit!"),
		"is not tainted":                        stateOf("google_folder.units"),
	} {
		t.Run(want, func(t *testing.T) {
			res := startRun(t, planRun{init: &initFiles{}, env: withOperations("1-resman", "untaint google_folder.units"),
				answers: []fakecli.Rule{withoutOperations(resman, prior)}})
			msg := runStopped(t, res)
			if !strings.Contains(msg, "untaint google_folder.units") || !strings.Contains(msg, want) {
				t.Errorf("message %q does not contain \"untaint google_folder.units\" and %q", msg, want)
			}
			if res.Exists(sealed) {
				t.Errorf("%s/ left behind", sealed)
			}
		})
	}
}
