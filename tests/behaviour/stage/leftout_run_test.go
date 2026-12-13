// Behaviour tests for the modules stage 2 leaves out, in the Plan run and in Apply, one per
// scenario of openspec/changes/missing-app-blocks-only-its-modules/specs/plan-run/spec.md and
// specs/stage-apply/spec.md. The App fixtures of a valid run are apps_test.go's.
package behaviour_test

import (
	"strings"
	"testing"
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
