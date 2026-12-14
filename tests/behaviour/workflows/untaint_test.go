// Behaviour tests for .github/workflows/untaint.yaml, one per scenario of the requirement "The
// Untaint workflow only runs the commands" in
// openspec/changes/untaint-a-stage-object/specs/stage-untaint/spec.md. The workflow is read as
// text, with the line reader in lines_test.go and the helpers of apply_test.go and
// plan_test.go.
package workflows_test

import (
	"strings"
	"testing"
)

const untaintWorkflow = "untaint.yaml"

// inputNamed is the index in lines of the workflow_dispatch input name, or -1.
func inputNamed(lines []line, name string) int {
	inInputs := -1
	for i, l := range lines {
		if l.key == "inputs" {
			inInputs = l.indent
			continue
		}
		if inInputs >= 0 && l.indent <= inInputs {
			inInputs = -1
		}
		if inInputs >= 0 && l.key == name {
			return i
		}
	}
	return -1
}

// Scenario: Untaint starts by hand with a stage and an address
func TestUntaintStartsByHandWithAStageAndAnAddress(t *testing.T) {
	_, lines := read(t, untaintWorkflow)
	for _, l := range lines {
		if l.key == "if" {
			t.Errorf("line %d: key if:", l.n)
		}
	}
	on := topLevel(lines, "on")
	if on < 0 {
		on = topLevel(lines, `"on"`)
	}
	if on < 0 {
		t.Fatalf("no top-level `on:`")
	}
	if got := keys(direct(children(lines, on))); strings.Join(got, ",") != "workflow_dispatch" {
		t.Fatalf("`on:` holds %q, want exactly workflow_dispatch", got)
	}
	dispatch := on + 1
	if got := keys(direct(children(lines, dispatch))); strings.Join(got, ",") != "inputs" {
		t.Fatalf("workflow_dispatch holds %q, want only inputs", got)
	}
	inputs := direct(children(lines, dispatch+1))
	if got := keys(inputs); strings.Join(got, ",") != "address,stage" {
		t.Fatalf("the inputs are %q, want exactly stage and address", got)
	}
	fields := func(name string) (map[string]string, []string) {
		at := inputNamed(lines, name)
		out := map[string]string{}
		var options []string
		for i, c := range children(lines, at) {
			if c.key != "" && c.indent == direct(children(lines, at))[0].indent {
				out[c.key] = c.value
				if c.key == "options" {
					for _, o := range direct(children(lines, at+1+i)) {
						options = append(options, unquote(o.text))
					}
				}
			}
		}
		return out, options
	}
	stage, options := fields("stage")
	if stage["type"] != "choice" || stage["required"] != "true" {
		t.Errorf("the input stage is type %q, required %q; want a required choice", stage["type"], stage["required"])
	}
	if strings.Join(options, ",") != "0-bootstrap,1-resman,2-workloads" {
		t.Errorf("the stage's options are %q, want 0-bootstrap, 1-resman and 2-workloads", options)
	}
	address, _ := fields("address")
	if address["type"] != "string" || address["required"] != "true" {
		t.Errorf("the input address is type %q, required %q; want a required string", address["type"], address["required"])
	}
	name := topLevel(lines, "name")
	if name < 0 {
		t.Fatalf("no top-level `name:`")
	}
	if got := lines[name].value; got != "Setup · Untaint" {
		t.Errorf("name: %q, want \"Setup · Untaint\"", got)
	}
}

// Scenario: Untaint's workflow holds no GitHub or Gandi credential
func TestUntaintsWorkflowHoldsNoGitHubOrGandiCredential(t *testing.T) {
	text, lines := read(t, untaintWorkflow)
	lower := strings.ToLower(text)
	for _, s := range []string{"secrets.", "create-github-app-token", "gandi"} {
		if strings.Contains(lower, s) {
			t.Errorf("the workflow contains %q", s)
		}
	}
	workflow, job := 0, 0
	for i, l := range lines {
		if l.key != "permissions" {
			continue
		}
		got := strings.Join(permissionsOf(t, lines, i), "; ")
		if l.indent == 0 {
			workflow++
			if got != "contents: read" {
				t.Errorf("line %d: the workflow's permissions are %q, want only contents: read", l.n, got)
			}
			continue
		}
		job++
		if got != "contents: read; id-token: write" {
			t.Errorf("line %d: the job's permissions are %q, want only contents: read and id-token: write", l.n, got)
		}
	}
	if workflow != 1 || job != 1 {
		t.Errorf("%d top-level and %d job permissions: blocks, want 1 of each", workflow, job)
	}
	allowed := map[string]bool{
		"actions/checkout":                    true,
		"./.github/actions/install-toolchain": true,
		"google-github-actions/auth":          true,
	}
	for _, st := range steps(lines) {
		if uses, ok := st.field("uses"); ok {
			if action, _, _ := strings.Cut(uses, "@"); !allowed[action] {
				t.Errorf("line %d: a step uses %s, which is not actions/checkout, ./.github/actions/install-toolchain or google-github-actions/auth", st.start, uses)
			}
		}
	}
}
