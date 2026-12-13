// Behaviour tests for the modules stage 2 leaves out, in the Plan run and in Apply, one per
// scenario of openspec/changes/missing-app-blocks-only-its-modules/specs/plan-run/spec.md and
// specs/stage-apply/spec.md. The App fixtures of a valid run are apps_test.go's.
package behaviour_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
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
