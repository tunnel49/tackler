// Behaviour tests for the Plan run's maintenance operations (openspec/changes/archive/
// 2026-12-14-sealed-maintenance-operations, specs plan-run and stage-plan), one per scenario, each named
// after it. They call stage.Main in-process with the fakes, as planrun_test.go does; the
// operations come from OPERATIONS_STAGE and OPERATIONS, as the Plan workflow passes them.
package behaviour_test

import (
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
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
		"no stage":         {env: map[string]string{"OPERATIONS": "untaint google_folder.units"}},
		"no operations":    {env: withOperations("1-resman", "")},
		"unknown stage":    {env: withOperations("3-other", "untaint google_folder.units")},
		"blank operations": {env: withOperations("1-resman", " ;\n ; ")},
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

// --- Requirement: The operations are planned on the runner only ---

// copyDir is where the run plans stage s with its operations: a copy of the stage beside it
// (design.md Decision 3).
func copyDir(s roStage) string { return "tofu/.operations-" + s.name }

// withOperationsPlan answers OpenTofu in stage s's copy: the copy's initialisation, an untaint,
// and its plan with the operations, which exits with code and saves "plan with operations".
func withOperationsPlan(s roStage, plan tofuplan.Plan, code int) []fakecli.Rule {
	dir := copyDir(s)
	return []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: initStdout}, "tofu", "init").In(dir),
		fakecli.Prefix(fakecli.Answer{}, "tofu", "untaint").In(dir),
		fakecli.Prefix(fakecli.Answer{Stdout: planStdout, Exit: code, Files: map[string]string{"plan.tfplan": "plan with operations"}}, "tofu", "plan").In(dir),
		fakecli.Exact(fakecli.Answer{Stdout: plan.JSON()}, "tofu", "show", "-json", "plan.tfplan").In(dir),
	}
}

// operationsRun is a valid run with operations ops for stage s, whose state is prior, whose
// plan without them is a no-change plan, and whose plan with them is plan, exiting code.
func operationsRun(t *testing.T, s roStage, ops string, prior *tofuplan.State, plan tofuplan.Plan, code int, more ...fakecli.Rule) inproc.Result {
	t.Helper()
	answers := append(more, withoutOperations(s, prior))
	answers = append(answers, withOperationsPlan(s, plan, code)...)
	return startRun(t, planRun{init: &initFiles{}, env: withOperations(s.name, ops), answers: answers})
}

// Scenario: Untaint is planned on a copy of the state
func TestUntaintIsPlannedOnACopyOfTheState(t *testing.T) {
	res := operationsRun(t, resman, "untaint google_folder.units", stateOf("google_folder.units!"), validPlan(), 2)
	untaints := calls(res, "tofu", "untaint")
	if len(untaints) != 1 {
		t.Fatalf("OpenTofu untaints %d times, want once; calls:\n%s", len(untaints), callList(res))
	}
	u := untaints[0]
	if !slices.Contains(u.Args, "google_folder.units") || !slices.Contains(u.Args, "-lock=false") {
		t.Errorf("%s: want google_folder.units untainted with -lock=false", u.Line())
	}
	in := res.Rel(u.Dir)
	if in == resman.dir() || strings.HasPrefix(in, resman.dir()+"/") {
		t.Errorf("%s runs in the stage's own directory %s", u.Line(), in)
	}
	// The copy holds the state: it is initialised from it before the untaint, and planned after.
	at := slices.IndexFunc(res.Calls, func(c fakecli.Call) bool { return c.Is("tofu", "untaint") })
	migrated, plannedAfter := false, false
	for i, c := range res.Calls {
		if res.Rel(c.Dir) != in {
			continue
		}
		if i < at && c.Is("tofu", "init") && slices.Contains(c.Args, "-migrate-state") {
			migrated = true
		}
		if i > at && c.Is("tofu", "plan") && slices.Contains(c.Args, "-refresh=false") {
			plannedAfter = true
		}
	}
	if !migrated || !plannedAfter {
		t.Errorf("the copy in %s is not initialised from the state before the untaint (%t) or planned with -refresh=false after it (%t); calls:\n%s", in, migrated, plannedAfter, callList(res))
	}
	for _, c := range res.Calls {
		if c.Program == "tofu" && res.Rel(c.Dir) == resman.dir() && !c.Is("tofu", "init") && !c.Is("tofu", "plan") && !c.Is("tofu", "show") {
			t.Errorf("%s runs in %s", c.Line(), resman.dir())
		}
	}
	if res.Exists(in) {
		t.Errorf("the copy %s is left behind", in)
	}
}

// Scenario: The plan of the operations is the one sealed
func TestThePlanOfTheOperationsIsTheOneSealed(t *testing.T) {
	answers := append([]fakecli.Rule{withoutOperations(resman, stateOf("google_folder.units!"))}, withOperationsPlan(resman, validPlan(), 2)...)
	res := startRun(t, planRun{changes: resman.name, init: &initFiles{plan: "plan without operations of %s"},
		env: withOperations(resman.name, "untaint google_folder.units"), answers: answers})
	succeeded(t, res)
	got := readFiles(t, res.Path(sealed))[resman.name+"/plan.tfplan"]
	if got != "plan with operations" {
		t.Errorf("%s/%s/plan.tfplan holds %q, want %q", sealed, resman.name, got, "plan with operations")
	}
}

// --- Requirement: The operations are sealed with the plan ---

// opened is what `plan-id open` reports of run's sealed plan, at the run's commit.
func opened(t *testing.T, run inproc.Result, s roStage) inproc.Result {
	t.Helper()
	id := planIDOf(t, run)
	res := inproc.Invoke(t, inproc.Invocation{
		Env:   map[string]string{"PLAN_ID": id, "GITHUB_SHA": commit},
		Files: map[string]string{s.dir() + "/main.tf": "# the stage\n"},
		Prepare: func(t testing.TB, dir string) {
			copyTree(t, run.Path(sealed), filepath.Join(dir, "fetched"))
		},
	}, func(dir string, env []string, stdout, stderr io.Writer) int {
		return planid.Main(dir, []string{"open", "fetched"}, env, stdout, stderr)
	})
	if res.Code != 0 {
		t.Fatalf("plan-id open: exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	return res
}

// Scenario: The record holds the operations
func TestTheRecordHoldsTheOperations(t *testing.T) {
	run := operationsRun(t, resman, "untaint   google_folder.units", stateOf("google_folder.units!"), validPlan(), 2)
	succeeded(t, run)
	res := opened(t, run, resman)
	for _, l := range []string{"stage=1-resman", "operations=untaint google_folder.units"} {
		if !hasLine(res.Output, l) {
			t.Errorf("plan-id open does not report %s; GITHUB_OUTPUT:\n%s", l, res.Output)
		}
	}
}

// Scenario: Operations are sealed without other changes
func TestOperationsAreSealedWithoutOtherChanges(t *testing.T) {
	res := operationsRun(t, resman, "untaint google_folder.units", stateOf("google_folder.units!"), tofuplan.Plan{}, 0)
	succeeded(t, res)
	for _, l := range []string{"stage=1-resman", "changes=true"} {
		if !hasLine(res.Output, l) {
			t.Errorf("GITHUB_OUTPUT does not hold %s:\n%s", l, res.Output)
		}
	}
	if ids := planIDs(res.Summary); len(ids) != 1 {
		t.Errorf("the run page shows %d plan IDs, want 1\nsummary:\n%s", len(ids), res.Summary)
	}
}

// Scenario: Other operations give another plan ID
func TestOtherOperationsGiveAnotherPlanID(t *testing.T) {
	prior := stateOf("google_folder.units!", "google_folder.audit!")
	a := operationsRun(t, resman, "untaint google_folder.units", prior, validPlan(), 2)
	b := operationsRun(t, resman, "untaint google_folder.audit", prior, validPlan(), 2)
	if idA, idB := planIDOf(t, a), planIDOf(t, b); idA[strings.Index(idA, "-"):] == idB[strings.Index(idB, "-"):] {
		t.Errorf("both runs seal with hash %s, want different ones", idA)
	}
}

// deleteOf is a change that destroys the object at address: the stage's code no longer has it.
func deleteOf(address string) tofuplan.Change {
	return tofuplan.Change{Address: address, Actions: []string{"delete"}, Before: folder("Old")}
}

// createOf is a change that creates the object at address: the stage's code has it, the state not.
func createOf(address string) tofuplan.Change {
	return tofuplan.Change{Address: address, Actions: []string{"create"}, After: folder("New")}
}

// --- Requirement: The run page lists the operations first ---

// Scenario: The operations on the run page
func TestTheOperationsOnTheRunPage(t *testing.T) {
	res := operationsRun(t, resman, "untaint google_folder.units; forget google_folder.old", stateOf("google_folder.units!", "google_folder.old"),
		validPlan(), 2, withoutOperations(resman, stateOf("google_folder.units!", "google_folder.old"), deleteOf("google_folder.old")))
	succeeded(t, res)
	got := headings(res.Summary)
	if len(got) == 0 || got[0] != "## Operations for stage 1-resman" {
		t.Errorf("the run page's first section is not \"## Operations for stage 1-resman\": %q", got)
	}
	inOrder(t, res.Summary, "## Operations for stage 1-resman", "## Stage 0-bootstrap", "## Stage 1-resman")
	if s := sectionFrom(res.Summary, "## Operations for stage 1-resman"); !strings.Contains(s, "```\nuntaint google_folder.units\nforget google_folder.old\n```") {
		t.Errorf("the operations section does not list both operations in a code block:\n%s", s)
	}
}

// checkStops runs operations ops for stage 1 whose plan without them is made against prior and
// proposes changes, and checks that the run stops with a message holding each of want.
func checkStops(t *testing.T, ops string, prior *tofuplan.State, changes []tofuplan.Change, want ...string) {
	t.Helper()
	res := operationsRun(t, resman, ops, prior, validPlan(), 2, withoutOperations(resman, prior, changes...))
	msg := runStopped(t, res)
	for _, w := range want {
		if !strings.Contains(msg, w) {
			t.Errorf("message %q does not contain %q", msg, w)
		}
	}
	if len(calls(res, "tofu", "untaint")) > 0 || res.Exists(sealed) {
		t.Errorf("the operations were planned or sealed; calls:\n%s", callList(res))
	}
}

// Scenario: Import of an object in the state or not in the code
func TestImportOfAnObjectInTheStateOrNotInTheCode(t *testing.T) {
	op := "import google_folder.units folders/1"
	t.Run("in the state", func(t *testing.T) {
		checkStops(t, op, stateOf("google_folder.units"), nil, op, "is already in the state of stage 1-resman")
	})
	t.Run("not in the code", func(t *testing.T) {
		checkStops(t, op, stateOf(), []tofuplan.Change{createOf("google_folder.other")}, op, "is not in the code of stage 1-resman")
	})
}

// importOf is a change that imports the object at address with id, changing nothing else.
func importOf(address, id string) tofuplan.Change {
	return tofuplan.Change{Address: address, Actions: []string{"no-op"}, Before: folder("Units"), After: folder("Units"),
		Importing: &tofuplan.Importing{ID: id}}
}

// Scenario: A plan that imports more than the import operations is not kept
func TestAPlanThatImportsMoreThanTheImportOperationsIsNotKept(t *testing.T) {
	prior := stateOf()
	res := operationsRun(t, resman, "import google_folder.units folders/1", prior,
		tofuplan.Plan{Changes: []tofuplan.Change{importOf("google_folder.units", "folders/1"), importOf("google_folder.audit", "folders/2")}}, 2,
		withoutOperations(resman, prior, createOf("google_folder.units")))
	msg := runStopped(t, res)
	if !strings.Contains(msg, "stage 1-resman would adopt google_folder.audit") || strings.Contains(msg, "google_folder.units") {
		t.Errorf("message %q does not name google_folder.audit alone as adopted", msg)
	}
	if res.Exists(sealed) {
		t.Errorf("%s/ left behind", sealed)
	}
}

// Scenario: An import operation's import is kept (spec stage-plan)
func TestAnImportOperationsImportIsKept(t *testing.T) {
	prior := stateOf()
	res := operationsRun(t, resman, "import google_folder.units folders/123", prior,
		tofuplan.Plan{Changes: []tofuplan.Change{importOf("google_folder.units", "folders/123")}}, 2,
		withoutOperations(resman, prior, createOf("google_folder.units")))
	succeeded(t, res)
	if !res.Exists(sealed + "/1-resman/plan.tfplan") {
		t.Errorf("stage 1-resman is not sealed")
	}
}

// Scenario: Forget of an object not in the state or still in the code
func TestForgetOfAnObjectNotInTheStateOrStillInTheCode(t *testing.T) {
	op := "forget google_folder.old"
	t.Run("not in the state", func(t *testing.T) {
		checkStops(t, op, stateOf("google_folder.units"), nil, op, "is not in the state of stage 1-resman")
	})
	t.Run("still in the code", func(t *testing.T) {
		checkStops(t, op, stateOf("google_folder.old"), nil, op, "is still in the code of stage 1-resman")
	})
}

// Scenario: Move between the wrong addresses
func TestMoveBetweenTheWrongAddresses(t *testing.T) {
	op := "move google_folder.a google_folder.b"
	gone, wanted := deleteOf("google_folder.a"), createOf("google_folder.b")
	cases := []struct {
		reason  string
		prior   *tofuplan.State
		changes []tofuplan.Change
	}{
		{"google_folder.a is not in the state", stateOf(), []tofuplan.Change{wanted}},
		{"google_folder.a is still in the code", stateOf("google_folder.a"), []tofuplan.Change{wanted}},
		{"google_folder.b is already in the state", stateOf("google_folder.a", "google_folder.b"), []tofuplan.Change{gone}},
		{"google_folder.b is not in the code", stateOf("google_folder.a"), []tofuplan.Change{gone}},
	}
	for _, c := range cases {
		t.Run(c.reason, func(t *testing.T) {
			checkStops(t, op, c.prior, c.changes, op, c.reason)
		})
	}
}

// Scenario: Operations one per line or separated by semicolons
func TestOperationsOnePerLineOrSeparatedBySemicolonsAreSealed(t *testing.T) {
	prior := stateOf("google_folder.units!", "google_folder.old", "google_folder.a")
	run := operationsRun(t, resman, "untaint google_folder.units\n\nforget google_folder.old; move google_folder.a google_folder.b\n", prior, validPlan(), 2,
		withoutOperations(resman, prior, deleteOf("google_folder.old"), deleteOf("google_folder.a"), createOf("google_folder.b")))
	succeeded(t, run)
	res := opened(t, run, resman)
	if l := "operations=untaint google_folder.units; forget google_folder.old; move google_folder.a google_folder.b"; !hasLine(res.Output, l) {
		t.Errorf("plan-id open does not report %s; GITHUB_OUTPUT:\n%s", l, res.Output)
	}
}

// Scenario: Later stages are not used
func TestLaterStagesAreNotUsed(t *testing.T) {
	res := operationsRun(t, resman, "untaint google_folder.units", stateOf("google_folder.units!"), validPlan(), 2)
	succeeded(t, res)
	notReached(t, res, workloads)
}

// Upstream errors (spec upstream-errors): OpenTofu failing in the stage's copy stops the run
// with its own message.
func TestTheCopysOpenTofuErrorsReachTheLog(t *testing.T) {
	cases := []struct{ name, stderr, want string }{
		{"init", "Error: Failed to get existing workspaces: storage: object doesn't exist\n", "doesn't exist"},
		{"untaint", "Error: No such resource instance\n", "No such resource instance"},
		{"plan", "Error: Invalid import id argument\n", "Invalid import id argument"},
		{"show", "Error: Failed to read the given file as a state or plan file\n", "Failed to read the given file"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fail := fakecli.Prefix(fakecli.Answer{Stderr: c.stderr, Exit: 1}, "tofu", c.name).In(copyDir(resman))
			res := operationsRun(t, resman, "untaint google_folder.units", stateOf("google_folder.units!"), validPlan(), 2, fail)
			msg := runStopped(t, res)
			if !strings.Contains(msg, c.want) || !strings.Contains(msg, "stage 1-resman") {
				t.Errorf("message %q does not hold OpenTofu's %q and the stage", msg, c.want)
			}
			if res.Exists(copyDir(resman)) || res.Exists(sealed) {
				t.Errorf("the copy or %s/ is left behind", sealed)
			}
		})
	}
}

// --- Requirement: Stage 2's tainted sign-in service is cleared through Plan and Apply ---

const service = "google_cloud_run_v2_service.tackler"

// serviceChange is a change of the sign-in service: replaced, or updated in place.
func serviceChange(actions ...string) tofuplan.Change {
	return tofuplan.Change{Address: service, Actions: actions,
		Before: map[string]any{"name": "tackler", "template": []any{map[string]any{"revision": "old"}}},
		After:  map[string]any{"name": "tackler", "template": []any{map[string]any{"revision": "new"}}}}
}

// stage2Settings are the settings the repository's tofu/2-workloads/ declares beyond a valid run's.
var stage2Settings = map[string]string{"GITHUB_REPOSITORY_OWNER": owner, "BILLING_ACCOUNT": "0A0A0A-1B1B1B-2C2C2C",
	"SEED_PROJECT_NUMBER": "123456789012", "SIGNIN_IMAGE": digestA}

// Scenario: Plan seals the untaint and a plan without the replace
func TestPlanSealsTheUntaintAndAPlanWithoutTheReplace(t *testing.T) {
	op := "untaint " + service
	prior := stateOf(service + "!")
	env := withOperations(workloads.name, op)
	for k, v := range stage2Settings {
		env[k] = v
	}
	withText := "OpenTofu will perform the following actions:\n  # google_cloud_run_v2_service.tackler will be updated in-place\n"
	rules := []fakecli.Rule{
		withoutOperations(workloads, prior, serviceChange("delete", "create")),
		fakecli.Prefix(fakecli.Answer{Stdout: withText, Exit: 2, Files: map[string]string{"plan.tfplan": "plan with operations"}}, "tofu", "plan").In(copyDir(workloads)),
	}
	rules = append(rules, withOperationsPlan(workloads, tofuplan.Plan{Prior: stateOf(service), Changes: []tofuplan.Change{serviceChange("update")}}, 2)...)
	run := startRun(t, planRun{init: &initFiles{}, env: env, files: realStage(t, workloads.name), answers: rules})
	succeeded(t, run)
	if got := readFiles(t, run.Path(sealed))[workloads.name+"/plan.tfplan"]; got != "plan with operations" {
		t.Errorf("the sealed plan holds %q, want the plan with the operation", got)
	}
	if got := headings(run.Summary); len(got) == 0 || got[0] != "## Operations for stage 2-workloads" {
		t.Errorf("the run page's sections are %q, want the operations first", got)
	}
	if !strings.Contains(sectionFrom(run.Summary, "## Stage 2-workloads"), "will be updated in-place") {
		t.Errorf("stage 2's section does not show the plan with the operation:\n%s", run.Summary)
	}
	untaint := calls(run, "tofu", "untaint")
	if len(untaint) != 1 || !slices.Contains(untaint[0].Args, service) || run.Rel(untaint[0].Dir) != copyDir(workloads) {
		t.Errorf("want %s untainted once, in the copy; calls:\n%s", service, callList(run))
	}
	res := opened(t, run, workloads)
	for _, l := range []string{"stage=2-workloads", "operations=" + op} {
		if !hasLine(res.Output, l) {
			t.Errorf("plan-id open does not report %s; GITHUB_OUTPUT:\n%s", l, res.Output)
		}
	}
}

// The copy is planned with the run-only blocks and a local backend for its copy of the state
// (design.md Decision 3).
func TestTheCopyIsPlannedWithTheRunOnlyBlocks(t *testing.T) {
	prior := stateOf("google_folder.a")
	read := fakecli.Prefix(fakecli.Answer{Stdout: planStdout, Exit: 2, Files: map[string]string{"plan.tfplan": "plan with operations"},
		ReadFiles: []string{operationsFile, "operations_override.tf"}}, "tofu", "plan").In(copyDir(resman))
	res := operationsRun(t, resman, "move google_folder.a google_folder.b", prior, validPlan(), 2,
		read, withoutOperations(resman, prior, deleteOf("google_folder.a"), createOf("google_folder.b")))
	succeeded(t, res)
	var p fakecli.Call
	for _, c := range calls(res, "tofu", "plan") {
		if res.Rel(c.Dir) == copyDir(resman) {
			p = c
		}
	}
	if got := string(p.FileContents[operationsFile]); !strings.Contains(got, "moved {\n  from = google_folder.a\n  to   = google_folder.b\n}") {
		t.Errorf("the copy is planned with %s holding %q, want the moved block", operationsFile, got)
	}
	if got := string(p.FileContents["operations_override.tf"]); !strings.Contains(got, `backend "local"`) {
		t.Errorf("the copy is planned with operations_override.tf holding %q, want a local backend", got)
	}
	if res.Exists(resman.dir() + "/" + operationsFile) {
		t.Errorf("%s is written in the stage's own directory", operationsFile)
	}
}
