// Behaviour tests for the modules stage 2 leaves out, in the Plan run and in Apply, one per
// scenario of openspec/changes/archive/2026-12-13-missing-app-blocks-only-its-modules/specs/plan-run/spec.md and
// specs/stage-apply/spec.md. The App fixtures of a valid run are apps_test.go's.
package behaviour_test

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
	tackler "github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

const noPlanningClientID = "config/github/apps/planning.client-id"

// labelsOnly is a stage 2 plan that changes module labels only.
var labelsOnly = showJSON([]change{{"module.labels", []string{"update"}}}, false)

// Requirement: The run page's last section names the modules left out

// Scenario: Modules left out when stage 2 is to apply
func TestModulesLeftOutWhenStage2IsToApply(t *testing.T) {
	res := startRun(t, planRun{changes: workloads.name, show: labelsOnly, remove: []string{noPlanningClientID}})
	succeeded(t, res)
	inOrder(t, res.Summary, "## Stage 2-workloads", leftOutSection, "## Stage to apply: 2-workloads")
	last := lastSection(res.Summary)
	if !strings.HasPrefix(last, "## Stage to apply: 2-workloads\n") {
		t.Errorf("the last section does not start with `## Stage to apply: 2-workloads`:\n%s", res.Summary)
	}
	for _, line := range []string{"Modules that need write access at Apply: labels", "Left out until their Apps are ready: planning"} {
		if !hasLine(last, line) {
			t.Errorf("the last section has no line %q:\n%s", line, last)
		}
	}
}

// Scenario: Modules left out when nothing changed
func TestModulesLeftOutWhenNothingChanged(t *testing.T) {
	res := startRun(t, planRun{remove: []string{noPlanningClientID}})
	succeeded(t, res)
	last := lastSection(res.Summary)
	if !strings.HasPrefix(last, "## Nothing to apply\n") {
		t.Errorf("the last section does not start with `## Nothing to apply`:\n%s", res.Summary)
	}
	if line := "Left out until their Apps are ready: planning"; !hasLine(last, line) {
		t.Errorf("the last section has no line %q:\n%s", line, last)
	}
}

// Scenario: No line when nothing is left out
func TestNoLineWhenNothingIsLeftOut(t *testing.T) {
	res := startRun(t, planRun{changes: workloads.name, show: labelsOnly})
	succeeded(t, res)
	if hasLineStarting(res.Summary, "Left out until their Apps are ready") {
		t.Errorf("the run page names modules left out:\n%s", res.Summary)
	}
}

// Requirement: Leaving out every credentialed module is a valid result

// readOnlyNotReady leaves the read-only App's key without an enabled version.
var readOnlyNotReady = []fakecli.Rule{versionsOf("readonly", "PENDING_IMPORT")}

// Scenario: Every module left out and nothing else changes
func TestEveryModuleLeftOutAndNothingElseChanges(t *testing.T) {
	res := startRun(t, planRun{answers: readOnlyNotReady, files: map[string]string{"sealed-plan/plan-meta.json": "stale"}})
	succeeded(t, res)
	for _, line := range []string{"stage=", "changes=false"} {
		if !hasLine(res.Output, line) {
			t.Errorf("GITHUB_OUTPUT has no line %q:\n%s", line, res.Output)
		}
	}
	if res.Exists("sealed-plan") {
		t.Error("sealed-plan/ exists afterwards")
	}
	last := lastSection(res.Summary)
	if !strings.HasPrefix(last, "## Nothing to apply\n") || !hasLine(last, "Left out until their Apps are ready: labels, planning, repos") {
		t.Errorf("the last section is not `## Nothing to apply` with the modules left out:\n%s", res.Summary)
	}
}

// Scenario: Every module left out and a project changes
func TestEveryModuleLeftOutAndAProjectChanges(t *testing.T) {
	show := showJSON([]change{{`module.unit["weave"].module.project["example"]`, []string{"create"}}}, false)
	res := startRun(t, planRun{answers: readOnlyNotReady, changes: workloads.name, show: show})
	succeeded(t, res)
	for _, line := range []string{"stage=2-workloads", "changes=true", "modules=unit"} {
		if !hasLine(res.Output, line) {
			t.Errorf("GITHUB_OUTPUT has no line %q:\n%s", line, res.Output)
		}
	}
	if !res.Exists("sealed-plan/2-workloads/plan.tfplan") {
		t.Error("stage 2-workloads is not sealed")
	}
	last := lastSection(res.Summary)
	for _, line := range []string{"Modules that need write access at Apply: unit", "Left out until their Apps are ready: labels, planning, repos"} {
		if !hasLine(last, line) {
			t.Errorf("the last section has no line %q:\n%s", line, last)
		}
	}
}

// Requirement: The plan ID changes with anything sealed

// Scenario: Different modules left out give a different plan ID
func TestDifferentModulesLeftOutGiveADifferentPlanID(t *testing.T) {
	first := sealRun(t, planRun{changes: workloads.name, show: labelsOnly, remove: []string{noPlanningClientID}})
	succeeded(t, first)
	second := sealRun(t, planRun{changes: workloads.name, show: labelsOnly,
		remove: []string{noPlanningClientID, "config/github/apps/repos.client-id"}})
	succeeded(t, second)
	if a, b := planIDOf(t, first), planIDOf(t, second); a == b {
		t.Errorf("both runs show the plan ID %s, want different ones", a)
	}
}

// Requirement: A run with a stage to apply seals it for Apply

// Scenario: The modules left out are sealed for Apply
func TestTheModulesLeftOutAreSealedForApply(t *testing.T) {
	run := sealRun(t, planRun{changes: workloads.name, show: labelsOnly, remove: []string{noPlanningClientID}})
	succeeded(t, run)
	id := planIDOf(t, run)
	planLines, _ := leftOutLines(t, run.Summary)
	planLine := moduleLine(planLines, "planning")
	if planLine == "" {
		t.Fatalf("the Plan run's page has no line for planning:\n%s", run.Summary)
	}

	opened := inproc.Invoke(t, inproc.Invocation{
		Env:   map[string]string{"PLAN_ID": id, "GITHUB_SHA": commit},
		Files: map[string]string{workloads.dir() + "/main.tf": "# stage 2\n"},
		Prepare: func(t testing.TB, dir string) {
			copyTree(t, run.Path(sealed), filepath.Join(dir, "fetched"))
		},
	}, func(dir string, env []string, stdout, stderr io.Writer) int {
		return planid.Main(dir, []string{"open", "fetched"}, env, stdout, stderr)
	})
	if opened.Code != 0 {
		t.Fatalf("plan-id open: exit code = %d, want 0\nstderr:\n%s", opened.Code, opened.Stderr)
	}
	// stage apply runs in the directory plan-id open laid the seal over: its stage 2 files.
	placed := map[string]string{}
	for _, f := range files(t, opened.Path(wlDir)) {
		data, err := os.ReadFile(opened.Path(wlDir + "/" + f))
		if err != nil {
			t.Fatal(err)
		}
		placed[wlDir+"/"+f] = string(data)
	}
	res := startStage2(t, stage2{files: placed})
	wantStage2Applied(t, res)
	if got := excluded(onlyCall(t, res, "tofu", "plan")); strings.Join(got, ",") != "planning" {
		t.Errorf("stage apply leaves out %q, want planning and no other", got)
	}
	applyLines, _ := leftOutLines(t, res.Summary)
	if got := moduleLine(applyLines, "planning"); got != planLine {
		t.Errorf("Apply's page gives for planning:\n%s\nthe Plan run's page gave:\n%s", got, planLine)
	}
}

// --- Apply (spec stage-apply) ---

// planningReason is the reason a sealed plan gives for leaving out module planning.
const planningReason = "App `t49-tackler-tracking` isn't ready: config/github/apps/planning.client-id can't be read. " +
	"Make the App from its manifest on the App bootstrap page, " + bootstrapPage + ", and commit its client ID."

// sealedLeftOut are the files a sealed plan of stage 2 that left out modules places beside its
// saved plan: its record of the modules left out, made as the Plan run makes it.
func sealedLeftOut(t *testing.T, modules ...tackler.LeftOut) map[string]string {
	t.Helper()
	data, err := json.MarshalIndent(modules, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{wlDir + "/left-out.json": string(data) + "\n"}
}

// planningLeftOut is a sealed plan's record that left out module planning.
func planningLeftOut(t *testing.T) map[string]string {
	return sealedLeftOut(t, tackler.LeftOut{Module: "planning", Reason: planningReason})
}

// noCredentialFor checks that no token was made for module: no read token narrowed to its App
// and no token of its own App, and that OpenTofu got none as its token.
func noCredentialFor(t *testing.T, res s2result, module string) {
	t.Helper()
	for _, tok := range res.api.Tokens() {
		if tok.App == appName(module) {
			t.Errorf("a token of %s is made: %s", appName(module), tok.Value)
		}
		if isReadToken(t, res, tok.Value, module) {
			t.Errorf("a read token for %s is made: %s", module, tok.Value)
		}
	}
	for _, c := range calls(res.Result, "tofu") {
		if got := c.Lookup(tokenInput[module]); len(got) != 1 || got[0] != "none" {
			t.Errorf("%s: %s = %q, want only none", c.Line(), tokenInput[module], got)
		}
	}
}

// Requirement: Apply leaves out exactly the modules the approved plan left out

// Scenario: A module left out at Plan is left out at Apply
func TestAModuleLeftOutAtPlanIsLeftOutAtApply(t *testing.T) {
	res := startStage2(t, stage2{files: planningLeftOut(t)})
	wantStage2Applied(t, res)
	plan := onlyCall(t, res, "tofu", "plan")
	if got := excluded(plan); strings.Join(got, ",") != "planning" {
		t.Errorf("%s leaves out %q, want planning only", plan.Line(), got)
	}
	if apply := onlyCall(t, res, "tofu", "apply"); !hasArg(apply, "fresh.tfplan") {
		t.Errorf("%s does not apply the new plan, which leaves planning out", apply.Line())
	}
	noCredentialFor(t, res, "planning")
	for _, m := range []string{"labels", "repos"} {
		if got := plan.Lookup(tokenInput[m]); len(got) != 1 || !isReadToken(t, res, got[0], m) {
			t.Errorf("the new plan got %s = %q, want a read token for %s", tokenInput[m], got, m)
		}
	}
}

// Scenario: A module whose App became ready since Plan stays left out
// (in a valid stage 2 apply every App is ready and installed.)
func TestAModuleWhoseAppBecameReadySincePlanStaysLeftOut(t *testing.T) {
	res := startStage2(t, stage2{files: planningLeftOut(t)})
	wantStage2Applied(t, res)
	if got := excluded(onlyCall(t, res, "tofu", "plan")); strings.Join(got, ",") != "planning" {
		t.Errorf("the new plan leaves out %q, want planning", got)
	}
	noCredentialFor(t, res, "planning")
}

// Scenario: A module that was planned still needs its credential
func TestAModuleThatWasPlannedStillNeedsItsCredential(t *testing.T) {
	res := startStage2(t, stage2{files: planningLeftOut(t), github: func(api *githubapi.Server) {
		api.RefuseToken(appName("readonly"), readHalf(t, "repos"), 422, "example-refusal")
	}})
	msg := stopped(t, res.Result, wlFresh)
	mentions(t, msg, "can't get read access for module repos", "example-refusal")
	nothingApplied(t, res.Result)
	for _, c := range calls(res.Result, "tofu", "plan") {
		t.Errorf("the new plan is made: %s", c.Line())
	}
}

// Scenario: A sealed plan that left nothing out
// (a record that names no module, and a seal with no record.)
func TestASealedPlanThatLeftNothingOut(t *testing.T) {
	for name, files := range map[string]map[string]string{
		"empty record": sealedLeftOut(t),
		"no record":    nil,
	} {
		t.Run(name, func(t *testing.T) {
			res := startStage2(t, stage2{files: files})
			wantStage2Applied(t, res)
			if got := excluded(onlyCall(t, res, "tofu", "plan")); len(got) != 0 {
				t.Errorf("the new plan leaves out %q", got)
			}
			for _, m := range ghModules {
				if got := onlyCall(t, res, "tofu", "plan").Lookup(tokenInput[m]); len(got) != 1 || !isReadToken(t, res, got[0], m) {
					t.Errorf("the new plan got %s = %q, want a read token for %s", tokenInput[m], got, m)
				}
			}
		})
	}
}

// Requirement: Apply's run page names the modules left out and why

// Scenario: The run page names the modules left out
func TestApplysRunPageNamesTheModulesLeftOut(t *testing.T) {
	res := startStage2(t, stage2{files: planningLeftOut(t)})
	wantStage2Applied(t, res)
	inOrder(t, res.Summary, leftOutSection, wlApplied)
	lines, _ := leftOutLines(t, res.Summary)
	mentions(t, moduleLine(lines, "planning"), "config/github/apps/planning.client-id", bootstrapPage)
	access := accessSection(t, res)
	for _, line := range []string{"Write access: labels", "Read access only: repos"} {
		if !hasLine(access, line) {
			t.Errorf("the write access section has no line %q:\n%s", line, access)
		}
	}
}

// Scenario: No section when nothing was left out
func TestApplysRunPageHasNoSectionWhenNothingWasLeftOut(t *testing.T) {
	res := startStage2(t, stage2{})
	wantStage2Applied(t, res)
	if hasLineStarting(res.Summary, leftOutSection) {
		t.Errorf("the run page has a section on modules left out:\n%s", res.Summary)
	}
}

// hasArg reports whether c has the argument arg.
func hasArg(c fakecli.Call, arg string) bool {
	for _, a := range c.Args {
		if a == arg {
			return true
		}
	}
	return false
}

// Scenario: A module left out at Plan is left out at Apply
// (plans that disagree: the live objects are recorded in the state without the module left out,
// whose credential Apply never makes.)
func TestAModuleLeftOutAtPlanIsLeftOutWhenTheStateRecordsTheLiveObjects(t *testing.T) {
	res := startStage2(t, stage2{files: planningLeftOut(t), approved: planOf(labelsBug(), cloudRunNoOp()), fresh: planOf(labelsBug(), cloudRunTemplate())})
	stage2Refused(t, res)
	rs := refreshes(res.Result)
	if len(rs) != 1 {
		t.Fatalf("the live objects were recorded %d times, want once; calls:\n%s", len(rs), callList(res.Result))
	}
	if got := excluded(rs[0]); strings.Join(got, ",") != "planning" {
		t.Errorf("%s leaves out %q, want planning only", rs[0].Line(), got)
	}
	noCredentialFor(t, res, "planning")
}
