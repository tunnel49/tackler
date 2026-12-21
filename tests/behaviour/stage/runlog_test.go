// Behaviour tests for change summaries-in-the-log (openspec/specs/run-log/spec.md,
// openspec/changes/archive/2026-12-14-summaries-in-the-log): everything on the run page is in the log too, as plain text lines.
package behaviour_test

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

// logHolds checks that the log holds each of want as a whole line, trimmed of indentation.
func logHolds(t *testing.T, log string, want ...string) {
	t.Helper()
	lines := map[string]bool{}
	for _, l := range strings.Split(log, "\n") {
		lines[strings.TrimSpace(l)] = true
	}
	for _, w := range want {
		if !lines[w] {
			t.Errorf("the log has no line %q\nlog:\n%s", w, log)
		}
	}
}

// markdownLine is a line that only Markdown would write: a heading, a fence or a table's row.
var markdownLine = regexp.MustCompile("^\\s*(#{1,6} |```|\\|)")

// plainText checks that no line of the log is Markdown.
func plainText(t *testing.T, log string) {
	t.Helper()
	for _, l := range strings.Split(log, "\n") {
		if markdownLine.MatchString(l) {
			t.Errorf("the log holds the Markdown line %q, want plain text\nlog:\n%s", l, log)
		}
	}
}

// --- Requirement: Everything on a run's summary is also in its log ---

// Scenario: The Plan run's page is in the log
func TestThePlanRunsPageIsInTheLog(t *testing.T) {
	res := startRun(t, planRun{changes: factory.name})
	succeeded(t, res)
	id := planIDOf(t, res)
	logHolds(t, res.Stderr,
		"Stage 0-org-setup", "Changes: none", "State generation: "+runGeneration(bootstrap),
		strings.TrimSpace(noChangesOut),
		"Stage 2-project-factory", "Changes: yes (modules: labels, repos)", "State generation: "+runGeneration(factory),
		strings.TrimSpace(planStdout),
		"Stage to apply: 2-project-factory", "Plan ID:", id,
		"To apply it, start Setup · Apply (https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.")
	plainText(t, res.Stderr)
}

// Scenario: The Plan run's page is in the log (`stage plan <stage>`, one stage's section)
func TestOneStagesPlanSectionIsInTheLog(t *testing.T) {
	res := start(t, run{})
	if res.Code != 0 {
		t.Fatalf("exit %d\nstderr:\n%s", res.Code, res.Stderr)
	}
	logHolds(t, res.Stderr, "Stage 2-project-factory", "State generation: "+generation, strings.TrimSpace(planStdout))
	plainText(t, res.Stderr)
}

// Scenario: A plan line that looks like a workflow command stays text
func TestAPlanLineThatLooksLikeAWorkflowCommandStaysText(t *testing.T) {
	command := "::error::not a command"
	plan := fakecli.Answer{Stdout: command + "\n" + planStdout, Exit: 2, Files: map[string]string{"plan.tfplan": "saved"}}
	res := startRun(t, planRun{changes: factory.name, answers: []fakecli.Rule{fakecli.Prefix(plan, "tofu", "plan").In(factory.dir())}})
	succeeded(t, res)
	// The runner reads no command between `::stop-commands::<token>` and `::<token>::`.
	lines := strings.Split(res.Stderr, "\n")
	stop := regexp.MustCompile(`^::stop-commands::(\S+)$`)
	for i, l := range lines {
		if strings.TrimSpace(l) != command {
			continue
		}
		token := ""
		for j := i - 1; j >= 0 && token == ""; j-- {
			if m := stop.FindStringSubmatch(lines[j]); m != nil {
				token = m[1]
			} else if strings.HasPrefix(lines[j], "::") && strings.HasSuffix(lines[j], "::") {
				break // commands resumed before the line
			}
		}
		if token == "" || !slices.Contains(lines[i+1:], "::"+token+"::") {
			t.Errorf("the log's line %q is not between ::stop-commands::<token> and ::<token>::\nlog:\n%s", l, res.Stderr)
		}
		return
	}
	t.Errorf("the log has no line %q\nlog:\n%s", command, res.Stderr)
}

// Scenario: Apply's page is in the log (stage 2 applied, with write access for labels)
func TestApplysPageIsInTheLogWhenApplied(t *testing.T) {
	res := startStage2(t, stage2{})
	wantStage2Applied(t, res)
	logHolds(t, res.Stderr, "Stage 2-workloads: write access", "Write access: labels", "Read access only: planning, repos",
		"Stage 2-workloads: applied",
		"Apply's own plan of the live objects proposed the same changes as the approved plan, and was applied.")
	plainText(t, res.Stderr)
}

// Scenario: Apply's page is in the log (the untainted objects)
func TestApplysUntaintedSectionIsInTheLog(t *testing.T) {
	res := untaintApply(t, stage2{}, serviceAddr)
	wantStage2Applied(t, res)
	logHolds(t, res.Stderr, "Stage 2-workloads: untainted", "- "+serviceAddr)
	plainText(t, res.Stderr)
}

// Scenario: Apply's page is in the log (refused: each difference as one line)
func TestApplysNotAppliedSectionIsInTheLog(t *testing.T) {
	bug := tofuplan.Change{
		Address: bugAddr, Actions: updateAction,
		Before: map[string]any{"repository": "tackler", "name": "bug", "color": "d73a4a"},
		After:  map[string]any{"repository": "tackler", "name": "bug", "color": "ee0701"},
	}
	res := startStage2(t, stage2{fresh: planOf(labelsBug(), bug)})
	stage2Refused(t, res)
	logHolds(t, res.Stderr, "Stage 2-workloads: not applied",
		"Object: "+bugAddr+"; Approved plan: none; New plan: update; Attributes that differ: color",
		"The state now records the live objects as Apply read them, so this plan ID can't be applied. "+
			"Run Setup · Plan again: its plan shows the change they need, and its plan ID is the one to apply.")
	plainText(t, res.Stderr)
}
