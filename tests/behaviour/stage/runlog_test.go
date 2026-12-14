// Behaviour tests for change summaries-in-the-log (openspec/changes/summaries-in-the-log/specs/
// run-log/spec.md): everything on the run page is in the log too, as plain text lines.
package behaviour_test

import (
	"regexp"
	"strings"
	"testing"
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
	res := startRun(t, planRun{changes: resman.name})
	succeeded(t, res)
	id := planIDOf(t, res)
	logHolds(t, res.Stderr,
		"Stage 0-bootstrap", "Changes: none", "State generation: "+runGeneration(bootstrap),
		strings.TrimSpace(noChangesOut),
		"Stage 1-resman", "Changes: yes (modules: labels, repos)", "State generation: "+runGeneration(resman),
		strings.TrimSpace(planStdout),
		"Stage to apply: 1-resman", "Plan ID:", id,
		"To apply it, start Setup · Apply (https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.")
	plainText(t, res.Stderr)
}

// Scenario: The Plan run's page is in the log (`stage plan <stage>`, one stage's section)
func TestOneStagesPlanSectionIsInTheLog(t *testing.T) {
	res := start(t, run{})
	if res.Code != 0 {
		t.Fatalf("exit %d\nstderr:\n%s", res.Code, res.Stderr)
	}
	logHolds(t, res.Stderr, "Stage 1-resman", "State generation: "+generation, strings.TrimSpace(planStdout))
	plainText(t, res.Stderr)
}
