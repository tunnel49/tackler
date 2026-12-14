// Behaviour tests for Apply carrying out the sealed maintenance operations
// (openspec/changes/archive/2026-12-14-sealed-maintenance-operations, spec stage-apply), one per scenario, each
// named after it. They call stage.Main in-process with the fakes, as apply_test.go does; the
// operations come from OPERATIONS, as the Apply workflow passes plan-id open's output.
package behaviour_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/registry"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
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

// liveState answers `tofu show -json` with no plan file in the stage's directory: the live
// state, holding the given resources ("!" marks a tainted one).
func liveState(addresses ...string) fakecli.Rule {
	return fakecli.Exact(fakecli.Answer{Stdout: stateOf(addresses...).JSON()}, "tofu", "show", "-json").In(stageDir)
}

// untaintAnswer answers `tofu untaint` in the stage's directory.
func untaintAnswer(a fakecli.Answer) fakecli.Rule {
	return fakecli.Prefix(a, "tofu", "untaint").In(stageDir)
}

// Scenario: Untaint is done with the read-write access before the new plan
func TestUntaintIsDoneWithTheReadWriteAccessBeforeTheNewPlan(t *testing.T) {
	res := startApply(t, apply{env: map[string]string{"OPERATIONS": "untaint google_folder.units"},
		answers: []fakecli.Rule{liveState("google_folder.units!"), untaintAnswer(fakecli.Answer{})}})
	wantApplied(t, res)
	untaints := calls(res, "tofu", "untaint")
	if len(untaints) != 1 {
		t.Fatalf("OpenTofu untaints %d times, want once; calls:\n%s", len(untaints), callList(res))
	}
	u := untaints[0]
	if res.Rel(u.Dir) != stageDir || !slices.Contains(u.Args, "google_folder.units") || slices.Contains(u.Args, "-lock=false") {
		t.Errorf("%s in %s: want google_folder.units untainted in %s, with the state locked", u.Line(), res.Rel(u.Dir), stageDir)
	}
	if got := u.Lookup("GOOGLE_OAUTH_ACCESS_TOKEN"); len(got) != 1 || got[0] != rwToken {
		t.Errorf("%s acts with %q, want the read-write access %s", u.Line(), got, rwToken)
	}
	untaintAt := slices.IndexFunc(res.Calls, func(c fakecli.Call) bool { return c.Is("tofu", "untaint") })
	planAt := slices.IndexFunc(res.Calls, func(c fakecli.Call) bool { return c.Is("tofu", "plan") })
	if planAt < untaintAt {
		t.Errorf("the new plan (call %d) comes before the untaint (call %d)", planAt, untaintAt)
	}

	// Without operations OpenTofu untaints nothing and the live state is not shown.
	plain := startApply(t, apply{})
	wantApplied(t, plain)
	for _, c := range plain.Calls {
		if c.Is("tofu", "untaint") || (c.Program == "tofu" && slices.Equal(c.Args, []string{"show", "-json"})) {
			t.Errorf("without operations: %s", c.Line())
		}
	}
}

// Scenario: Operations are checked again against the live state
func TestOperationsAreCheckedAgainstTheLiveState(t *testing.T) {
	cases := []struct {
		ops   string
		state fakecli.Rule
		want  []string
	}{
		{"untaint google_folder.units", liveState("google_folder.units"), []string{"untaint google_folder.units", "is not tainted"}},
		{"import google_folder.audit folders/456", liveState("google_folder.units", "google_folder.audit"),
			[]string{"import google_folder.audit", "is already in the state of stage 1-resman"}},
		{"forget google_folder.old", liveState("google_folder.units"), []string{"forget google_folder.old", "is not in the state of stage 1-resman"}},
		{"move google_folder.a google_folder.b", liveState("google_folder.a", "google_folder.b"),
			[]string{"move google_folder.a google_folder.b", "google_folder.b is already in the state of stage 1-resman"}},
	}
	for _, c := range cases {
		t.Run(c.ops, func(t *testing.T) {
			res := startApply(t, apply{env: map[string]string{"OPERATIONS": c.ops}, answers: []fakecli.Rule{c.state, untaintAnswer(fakecli.Answer{})}})
			msg := applyStopped(t, res)
			mentions(t, msg, c.want...)
			if u := calls(res, "tofu", "untaint"); len(u) > 0 {
				t.Errorf("OpenTofu untaints: %s", u[0].Line())
			}
		})
	}
}

// Scenario: A failed untaint stops Apply with OpenTofu's message
func TestAFailedUntaintStopsApplyWithOpenTofusMessage(t *testing.T) {
	res := startApply(t, apply{env: map[string]string{"OPERATIONS": "untaint google_folder.units"},
		answers: []fakecli.Rule{liveState("google_folder.units!"), untaintAnswer(fakecli.Answer{Stderr: "Error: Failed to lock state\n", Exit: 1})}})
	msg := applyStopped(t, res)
	mentions(t, msg, "tofu untaint failed for stage 1-resman", "Failed to lock state")
}

// Scenario: Plans that differ after an untaint
func TestPlansThatDifferAfterAnUntaint(t *testing.T) {
	other := tofuplan.Plan{Changes: []tofuplan.Change{unitsUpdate("Other units")}}
	res := startApply(t, apply{env: map[string]string{"OPERATIONS": "untaint google_folder.units"}, fresh: &other,
		answers: []fakecli.Rule{liveState("google_folder.units!"), untaintAnswer(fakecli.Answer{})}})
	msg := refusedForDifference(t, res)
	mentions(t, msg, "the untaint of google_folder.units was done and stays", "run Setup · Plan again")
}

// Scenario: A sealed import operation is applied
func TestASealedImportOperationIsApplied(t *testing.T) {
	both := planOf(unitsUpdate("Business units"), auditImport())
	res := startApply(t, apply{env: map[string]string{"OPERATIONS": "import google_folder.audit folders/456"}, approved: both, fresh: both,
		answers: []fakecli.Rule{liveState("google_folder.units")}})
	wantApplied(t, res)
}

// Upstream errors (spec upstream-errors): the live state can't be shown for the operations'
// checks, and OpenTofu's message says why.
func TestTheLiveStateCantBeShownForTheOperations(t *testing.T) {
	fail := fakecli.Exact(fakecli.Answer{Stderr: "Error: Failed to load state: decryption failed\n", Exit: 1}, "tofu", "show", "-json").In(stageDir)
	res := startApply(t, apply{env: map[string]string{"OPERATIONS": "untaint google_folder.units"}, answers: []fakecli.Rule{fail}})
	msg := applyStopped(t, res)
	mentions(t, msg, "can't read the state of stage 1-resman", "decryption failed")
}

// operationsFile is the run-only file of the operations' blocks (design.md Decision 6).
const operationsFile = "sealed-operations.tf"

// The run-only blocks are written for the new plan and none is left (design.md Decision 6).
func TestTheRunOnlyBlocksAreWrittenForTheNewPlan(t *testing.T) {
	forget := tofuplan.Change{Address: "google_folder.old", Actions: []string{"forget"}, Before: folder("Old")}
	both := planOf(unitsUpdate("Business units"), forget)
	plan := fakecli.Prefix(fakecli.Answer{Stdout: newPlanText, Exit: 2, Files: map[string]string{"fresh.tfplan": "new plan of 1-resman"},
		ReadFiles: []string{operationsFile}}, "tofu", "plan").In(stageDir)
	res := startApply(t, apply{env: map[string]string{"OPERATIONS": "forget google_folder.old"}, approved: both, fresh: both,
		answers: []fakecli.Rule{liveState("google_folder.units", "google_folder.old"), plan}})
	wantApplied(t, res)
	plans := calls(res, "tofu", "plan")
	if len(plans) != 1 {
		t.Fatalf("OpenTofu plans %d times, want once", len(plans))
	}
	p := plans[0]
	if got := string(p.FileContents[operationsFile]); !strings.Contains(got, "removed {\n  from = google_folder.old\n") {
		t.Errorf("the new plan is made with %s holding %q, want a removed block for google_folder.old", operationsFile, got)
	}
	if res.Exists(stageDir + "/" + operationsFile) {
		t.Errorf("%s/%s is left behind", stageDir, operationsFile)
	}
}

// Scenario: Stage 2's tainted sign-in service is untainted and applied
func TestStage2sTaintedSignInServiceIsUntaintedAndApplied(t *testing.T) {
	img := builtImage(t)
	image := signinRegistry + "/" + signinRepository + "@" + img.digest
	object := func(revision string) map[string]any {
		return map[string]any{"name": "tackler", "location": "europe-north1", "template": []any{map[string]any{
			"revision": revision, "containers": []any{map[string]any{"image": image}}}}}
	}
	p := planOf(tofuplan.Change{Address: service, Actions: updateAction, Before: object("old"), After: object("new")})
	res := startStage2(t, stage2{
		approved: p, fresh: p, files: realStage(t, wlStage),
		env:      map[string]string{"BILLING_ACCOUNT": "0A0A0A-1B1B1B-2C2C2C", "SEED_PROJECT_NUMBER": "123456789012", "OPERATIONS": "untaint " + service},
		registry: func(reg *registry.Server) { reg.AcceptPushes(rwToken) },
		answers: []fakecli.Rule{
			fakecli.Exact(fakecli.Answer{Stdout: stateOf(service+"!", "module.labels.github_label.bug").JSON()}, "tofu", "show", "-json").In(wlDir),
			fakecli.Prefix(fakecli.Answer{}, "tofu", "untaint").In(wlDir),
		},
	})
	wantStage2Applied(t, res)
	untaint := onlyCall(t, res, "tofu", "untaint")
	if !slices.Contains(untaint.Args, service) || res.Rel(untaint.Dir) != wlDir {
		t.Errorf("%s in %s: want %s untainted in %s", untaint.Line(), res.Rel(untaint.Dir), service, wlDir)
	}
	if got := untaint.Lookup("GOOGLE_OAUTH_ACCESS_TOKEN"); len(got) != 1 || got[0] != rwToken {
		t.Errorf("%s acts with %q, want the read-write access", untaint.Line(), got)
	}
	untaintAt := slices.IndexFunc(res.Calls, func(c fakecli.Call) bool { return c.Is("tofu", "untaint") })
	planAt := slices.IndexFunc(res.Calls, func(c fakecli.Call) bool { return c.Is("tofu", "plan") })
	if planAt < untaintAt {
		t.Errorf("the new plan (call %d) comes before the untaint (call %d)", planAt, untaintAt)
	}
}
