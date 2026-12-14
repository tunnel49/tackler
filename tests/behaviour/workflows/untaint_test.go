// Behaviour tests for the workflow scenarios of change sealed-untaint
// (openspec/changes/sealed-untaint/specs/stage-untaint/spec.md): Plan's untaint inputs and how
// they and the opened plan's objects to untaint reach the commands. The workflows are read as
// text, with the line reader in lines_test.go.
package workflows_test

import (
	"strings"
	"testing"
)

// The untaint inputs and the settings they reach the command as (design.md, Decision 3).
const (
	untaintStageInput = "untaint-stage"
	untaintInput      = "untaint"
)

// dispatchInputs maps each input of the workflow's workflow_dispatch to its fields (a list
// field as its items joined by ","), failing the test without a workflow_dispatch.
func dispatchInputs(t *testing.T, lines []line) map[string]map[string]string {
	t.Helper()
	on := topLevel(lines, "on")
	if on < 0 {
		on = topLevel(lines, `"on"`)
	}
	if on < 0 {
		t.Fatalf("no top-level `on:`")
	}
	block := children(lines, on)
	for i := on + 1; i < len(lines) && lines[i].indent > lines[on].indent; i++ {
		if lines[i].key != "workflow_dispatch" || lines[i].indent != direct(block)[0].indent {
			continue
		}
		out := map[string]map[string]string{}
		for j := i + 1; j < len(lines) && lines[j].indent > lines[i].indent; j++ {
			if lines[j].key != "inputs" {
				continue
			}
			inputs := direct(children(lines, j))
			for _, in := range inputs {
				k := indexOf(lines, in)
				fields := map[string]string{}
				for _, f := range direct(children(lines, k)) {
					v := f.value
					if v == "" {
						var items []string
						for _, c := range children(lines, indexOf(lines, f)) {
							items = append(items, unquote(c.text))
						}
						v = strings.Join(items, ",")
					} else if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
						var items []string
						for _, it := range strings.Split(strings.Trim(v, "[]"), ",") {
							items = append(items, unquote(strings.TrimSpace(it)))
						}
						v = strings.Join(items, ",")
					}
					fields[f.key] = v
				}
				out[in.key] = fields
			}
		}
		return out
	}
	t.Fatalf("`on:` has no workflow_dispatch")
	return nil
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
	if stage["type"] != "choice" || stage["options"] != "none,0-bootstrap,1-resman,2-workloads" || stage["default"] != "none" {
		t.Errorf("input %s is %v, want a choice of none, 0-bootstrap, 1-resman, 2-workloads with default none", untaintStageInput, stage)
	}
	addresses := inputs[untaintInput]
	if d, ok := addresses["default"]; addresses["type"] != "string" || !ok || d != "" {
		t.Errorf("input %s is %v, want a string with an empty default", untaintInput, addresses)
	}
}
