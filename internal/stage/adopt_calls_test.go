package stage_test

// Unit tests of Plan's adoption check (design.md Decisions 1 and 6 of plan-refuses-adoption):
// the calls a stage with import blocks gets, in order, and the message's addresses.

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

var statePullCall = []string{"state", "pull"}

func importBlock(to string) string { return "import {\n  to = " + to + "\n  id = \"x\"\n}\n" }

// planResmanWith plans stage 2-project-factory with the given code files and state.
func planResmanWith(t *testing.T, code map[string]string, state string, planExit int) inproc.Result {
	f := factoryFake(t, planExit, fakecli.Exact(fakecli.Answer{Stdout: state}, "tofu", statePullCall...))
	files := map[string]string{}
	for name, content := range code {
		files["tofu/2-project-factory/"+name] = content
	}
	return runStage(t, f, options{Args: []string{"plan", "2-project-factory"}, Invocation: inproc.Invocation{
		Env: planSettings(), Files: files}})
}

// Scenario: An object already in the state is not adopted again
func TestImportBlocksAddOnePullOfTheStateAfterInit(t *testing.T) {
	res := planResmanWith(t, map[string]string{"adopt.tf": importBlock("google_folder.units")},
		`{"version":4,"resources":[{"mode":"managed","type":"google_folder","name":"units","instances":[{"attributes":{}}]}]}`, 2)
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	wantCalls(t, res, listCall, bucketsCall, tokenCall, describeCall, handedOnCall, initCall, statePullCall, planCall, showCall)
}

// Scenario: Every object to adopt is named
func TestAdoptedAddressesAreSorted(t *testing.T) {
	res := planResmanWith(t, map[string]string{
		"a.tf": importBlock("google_folder.z") + importBlock("google_folder.b"),
		"b.tf": importBlock("google_folder.m"),
	}, `{}`, 2)
	if res.Code != 1 || !strings.Contains(res.Stderr, "stage 2-project-factory would adopt google_folder.b, google_folder.m, google_folder.z (") {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	wantCalls(t, res, listCall, bucketsCall, tokenCall, describeCall, handedOnCall, initCall, statePullCall)
}

// Scenario: An import block with for_each or a computed address
func TestAnImportBlockPlanCantCheckStopsBeforeAnyCall(t *testing.T) {
	for name, code := range map[string]map[string]string{
		"for_each": {"a.tf": importBlock("google_folder.a"),
			"b.tf": "locals {}\n\nimport {\n  for_each = var.x\n  to = google_folder.f[each.key]\n  id = each.value\n}\n"},
		"computed": {"b.tf": "\n\n" + importBlock("google_folder.f[local.name]")},
		"no to":    {"b.tf.json": "\n\n" + `{"import": {"id": "x"}}`},
	} {
		t.Run(name, func(t *testing.T) {
			res := planResmanWith(t, code, `{}`, 2)
			want := "stage 2-project-factory has an import block Plan can't check (b.tf"
			if res.Code != 1 || !strings.Contains(res.Stderr, want) || !strings.Contains(res.Stderr, " line 3); write each object to adopt in its own import block, with to set to one literal address") {
				t.Fatalf("exit %d: %s", res.Code, res.Stderr)
			}
			if len(res.Calls) != 0 {
				t.Errorf("calls: %v", callLines(res))
			}
		})
	}
}

// Scenario: A saved plan that adopts is not kept
func TestASavedPlanThatImportsIsDiscarded(t *testing.T) {
	f := factoryFake(t, 2, fakecli.Exact(fakecli.Answer{Stdout: `{"resource_changes":[` +
		`{"address":"google_folder.units","change":{"actions":["no-op"],"importing":{"id":"folders/123"}}}]}`}, "tofu", showCall...))
	res := runStage(t, f, options{Args: []string{"plan", "2-project-factory"}, Invocation: inproc.Invocation{
		Env: planSettings(), Files: map[string]string{"tofu/2-project-factory/plan.tfplan": "saved"}}})
	if res.Code != 1 || !strings.Contains(res.Stderr, "stage 2-project-factory would adopt google_folder.units (not in its state yet)") {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	if res.Exists("tofu/2-project-factory/plan.tfplan") {
		t.Error("the saved plan is kept")
	}
}

// importingPlan is unitsPlan("Business units") that also imports the given addresses.
func importingPlan(addresses ...string) string {
	p := tofuplan.Plan{Changes: []tofuplan.Change{{Address: "google_folder.units", Actions: []string{"update"},
		Before: map[string]any{"display_name": "Units"}, After: map[string]any{"display_name": "Business units"}}}}
	for _, a := range addresses {
		p.Changes = append(p.Changes, tofuplan.Change{Address: a, Actions: []string{"no-op"},
			Before: map[string]any{"display_name": "X"}, After: map[string]any{"display_name": "X"},
			Importing: &tofuplan.Importing{ID: "folders/1"}})
	}
	return p.JSON()
}

// Scenario: The approved plan adopts an object
func TestApplyStopsForImportsInEitherPlanBeforeComparing(t *testing.T) {
	f := applyFake(t,
		fakecli.Exact(fakecli.Answer{Stdout: importingPlan("google_folder.z", "google_folder.b")}, "tofu", showApprovedCall...),
		fakecli.Exact(fakecli.Answer{Stdout: importingPlan("google_folder.b", "google_folder.c")}, "tofu", showFreshCall...))
	res := applyFactory(t, f)
	want := "::error::nothing was applied to stage 2-project-factory: the plan would adopt google_folder.b, google_folder.c, google_folder.z " +
		"(not sealed with the plan you approved); Apply imports only sealed objects: an import needs a description in tofu/2-project-factory/imports/ " +
		"beside its import block, and a new Setup · Plan\n"
	if res.Code != 1 || !strings.HasSuffix(res.Stderr, "\n"+want) {
		t.Fatalf("exit %d: %q", res.Code, res.Stderr)
	}
	wantProgramCalls(t, res, validApplyCalls[:7]...)
}

// Scenario: An object already in the state is not adopted again
func TestTheStateIsNeverPrinted(t *testing.T) {
	res := planResmanWith(t, map[string]string{"adopt.tf": importBlock("google_folder.units")},
		`{"version":4,"resources":[{"mode":"managed","type":"google_folder","name":"units","instances":[{"attributes":{"secret":"state-value-xyz"}}]}]}`, 2)
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	if strings.Contains(res.Stdout+res.Stderr, "state-value-xyz") {
		t.Errorf("the state is printed:\nstdout: %s\nstderr: %s", res.Stdout, res.Stderr)
	}
}
