// Behaviour tests for the workflow scenarios of change import-declared-state
// (openspec/changes/import-declared-state/specs/stage-import/spec.md): how the opened plan's
// objects to import reach `stage apply`. The workflows are read as text, with the line reader
// in lines_test.go.
package workflows_test

import (
	"strings"
	"testing"
)

// importsSetting is the setting `stage apply` reads the objects to import from (design.md,
// Decision 4).
const importsSetting = "IMPORTS"

// importsFromOpen checks that the step that runs `stage apply` gets IMPORTS through env: from
// the output imports of the step that runs `plan-id open`.
func importsFromOpen(t *testing.T, ss []step) {
	t.Helper()
	open := stepRunning(t, ss, "plan-id open")
	apply := stepRunning(t, ss, "stage apply")
	if open < 0 || apply < 0 {
		t.FailNow()
	}
	want := "${{ steps." + id(t, ss[open]) + ".outputs.imports }}"
	if v := ss[apply].entries("env")[importsSetting]; expr(v) != want {
		t.Errorf("line %d: the step that runs stage apply gets %s %q, want %s through env:", ss[apply].start, importsSetting, v, want)
	}
}

// noExpressionInRun checks that no run: holds an expression.
func noExpressionInRun(t *testing.T, ss []step) {
	t.Helper()
	for _, s := range ss {
		if run, ok := s.field("run"); ok && strings.Contains(run, "${{") {
			t.Errorf("line %d: a run: holds an expression: %q", s.start, run)
		}
	}
}

// Scenario: The imports never reach a shell line
func TestTheImportsNeverReachAShellLine(t *testing.T) {
	_, lines := read(t, applyWorkflow)
	ss := steps(lines)
	importsFromOpen(t, ss)
	noExpressionInRun(t, ss)
}

// Scenario: Apply is told the objects to import by the opened plan
func TestApplyIsToldTheObjectsToImportByTheOpenedPlan(t *testing.T) {
	_, lines := read(t, applyWorkflow)
	ss := steps(lines)
	importsFromOpen(t, ss)
	for _, s := range ss {
		for _, l := range s.lines {
			for _, ref := range inputRef.FindAllString(l.text, -1) {
				if ref != "inputs.plan" {
					t.Errorf("line %d: a step takes %s: %q", l.n, ref, l.text)
				}
			}
		}
	}
	noExpressionInRun(t, ss)
}
