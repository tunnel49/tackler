// Behaviour tests for the workflow scenarios of change sealed-untaint
// (openspec/specs/stage-untaint/spec.md): Plan's untaint inputs and how
// they and the opened plan's objects to untaint reach the commands. The workflows are read as
// text, with the line reader in lines_test.go.
package workflows_test

import (
	"regexp"
	"strings"
	"testing"
)

// The untaint inputs and the settings they reach the command as (design.md, Decision 3).
const (
	untaintStageInput = "untaint-stage"
	untaintInput      = "untaint"
)

// dispatchBlock is the block of the workflow's workflow_dispatch, failing the test without one.
func dispatchBlock(t *testing.T, lines []line) []line {
	t.Helper()
	on := topLevel(lines, "on")
	if on < 0 {
		on = topLevel(lines, `"on"`)
	}
	if on < 0 {
		t.Fatalf("no top-level `on:`")
	}
	for _, l := range direct(children(lines, on)) {
		if l.key == "workflow_dispatch" {
			return children(lines, indexOf(lines, l))
		}
	}
	t.Fatalf("`on:` has no workflow_dispatch")
	return nil
}

// dispatchInputs maps each input of the workflow's workflow_dispatch to its fields (a list
// field as its items joined by ","), failing the test without a workflow_dispatch.
func dispatchInputs(t *testing.T, lines []line) map[string]map[string]string {
	t.Helper()
	out := map[string]map[string]string{}
	for _, l := range direct(dispatchBlock(t, lines)) {
		if l.key != "inputs" {
			continue
		}
		for _, in := range direct(children(lines, indexOf(lines, l))) {
			fields := map[string]string{}
			for _, f := range direct(children(lines, indexOf(lines, in))) {
				fields[f.key] = listOrValue(lines, f)
			}
			out[in.key] = fields
		}
	}
	return out
}

// listOrValue is f's value, or the items of a list under it or in flow style joined by ",".
func listOrValue(lines []line, f line) string {
	var items []string
	switch v := f.value; {
	case v == "":
		for _, c := range children(lines, indexOf(lines, f)) {
			items = append(items, unquote(c.text))
		}
	case strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]"):
		for _, it := range strings.Split(strings.Trim(v, "[]"), ",") {
			items = append(items, unquote(strings.TrimSpace(it)))
		}
	default:
		return v
	}
	return strings.Join(items, ",")
}

// Scenario: Plan's untaint inputs
func TestPlansUntaintInputs(t *testing.T) {
	_, lines := read(t, planWorkflow)
	inputs := dispatchInputs(t, lines)
	if len(inputs) != 2 || inputs[untaintStageInput] == nil || inputs[untaintInput] == nil {
		t.Fatalf("workflow_dispatch's inputs are %v, want exactly %s and %s", inputs, untaintStageInput, untaintInput)
	}
	for name, in := range inputs {
		if r, ok := in["required"]; ok && r != "false" {
			t.Errorf("input %s: required: %s, want it not required", name, r)
		}
	}
	stage := inputs[untaintStageInput]
	if stage["type"] != "choice" || stage["options"] != "none,0-bootstrap,1-resman,2-project-factory,2-workloads" || stage["default"] != "none" {
		t.Errorf("input %s is %v, want a choice of none, 0-bootstrap, 1-resman, 2-project-factory, 2-workloads with default none", untaintStageInput, stage)
	}
	addresses := inputs[untaintInput]
	if d, ok := addresses["default"]; addresses["type"] != "string" || !ok || d != "" {
		t.Errorf("input %s is %v, want a string with an empty default", untaintInput, addresses)
	}
}

// Scenario: The untaint inputs never reach a shell line
func TestTheUntaintInputsNeverReachAShellLine(t *testing.T) {
	_, lines := read(t, planWorkflow)
	ss := steps(lines)
	for _, s := range ss {
		if run, ok := s.field("run"); ok && strings.Contains(run, "${{") {
			t.Errorf("line %d: a run: holds an expression: %q", s.start, run)
		}
	}
	at := planRunStep(t, ss)
	if at < 0 {
		t.FailNow()
	}
	env := ss[at].entries("env")
	for setting, input := range map[string]string{"UNTAINT_STAGE": untaintStageInput, "UNTAINT": untaintInput} {
		if v := env[setting]; expr(v) != "${{ inputs."+input+" }}" {
			t.Errorf("line %d: the step that runs stage plan-run gets %s %q, want ${{ inputs.%s }} through env:", ss[at].start, setting, v, input)
		}
	}
}

var inputRef = regexp.MustCompile(`inputs\.[A-Za-z0-9_-]+`)

// Scenario: Apply is told the objects to untaint by the opened plan
func TestApplyIsToldTheObjectsToUntaintByTheOpenedPlan(t *testing.T) {
	_, lines := read(t, applyWorkflow)
	ss := steps(lines)
	open := stepRunning(t, ss, "plan-id open")
	apply := stepRunning(t, ss, "stage apply")
	if open < 0 || apply < 0 {
		t.FailNow()
	}
	want := "${{ steps." + id(t, ss[open]) + ".outputs.untaint }}"
	if v := ss[apply].entries("env")["UNTAINT"]; expr(v) != want {
		t.Errorf("line %d: the step that runs stage apply gets UNTAINT %q, want %s through env:", ss[apply].start, v, want)
	}
	for _, s := range ss {
		for _, l := range s.lines {
			for _, ref := range inputRef.FindAllString(l.text, -1) {
				if ref != "inputs.plan" {
					t.Errorf("line %d: a step takes %s: %q", l.n, ref, l.text)
				}
			}
		}
		if run, ok := s.field("run"); ok && strings.Contains(run, "${{") {
			t.Errorf("line %d: a run: holds an expression: %q", s.start, run)
		}
	}
}
