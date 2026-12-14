// Behaviour tests for .github/workflows/ci.yaml, one per scenario of the requirement "A
// maintenance pull request passes without the build and acceptance tests" in
// openspec/changes/maintenance-blocks/specs/state-maintenance/spec.md. The workflow is read as
// text, with the line reader in lines_test.go.
package workflows_test

import (
	"strings"
	"testing"
)

const ciWorkflow = "ci.yaml"

// Scenario: ci runs for every pull request
func TestCiRunsForEveryPullRequest(t *testing.T) {
	_, lines := read(t, ciWorkflow)
	on := topLevel(lines, "on")
	if on < 0 {
		on = topLevel(lines, `"on"`)
	}
	if on < 0 {
		t.Fatalf("no top-level `on:`")
	}
	onBlock := children(lines, on)
	if got := keys(direct(onBlock)); strings.Join(got, ",") != "pull_request,push" {
		t.Errorf("`on:` holds %q, want exactly pull_request and push", got)
	}
	for i := on + 1; i < len(lines) && lines[i].indent > lines[on].indent; i++ {
		l := lines[i]
		switch l.key {
		case "paths", "paths-ignore", "branches-ignore", "types", "tags", "tags-ignore":
			t.Errorf("line %d: `on:` filters by %s:", l.n, l.key)
		case "pull_request":
			if l.value != "" && l.value != "{}" && l.value != "null" || len(children(lines, i)) != 0 {
				t.Errorf("line %d: pull_request has a filter, want none", l.n)
			}
		case "branches":
			value := strings.Join(strings.Fields(strings.NewReplacer(`"`, "", "'", "").Replace(l.value)), "")
			if value == "" {
				var items []string
				for _, c := range children(lines, i) {
					items = append(items, unquote(c.text))
				}
				value = "[" + strings.Join(items, ",") + "]"
			}
			if value != "[spec-first]" {
				t.Errorf("line %d: push branches are %s, want [spec-first]", l.n, value)
			}
		}
	}

	jobs := topLevel(lines, "jobs")
	if jobs < 0 {
		t.Fatalf("no top-level `jobs:`")
	}
	var ci = -1
	for i, l := range lines {
		if i > jobs && l.indent > 0 && l.key == "ci" && l.indent == direct(children(lines, jobs))[0].indent {
			ci = i
		}
	}
	if ci < 0 {
		t.Fatalf("no job `ci`")
	}
	for _, l := range direct(children(lines, ci)) {
		if l.key == "if" {
			t.Errorf("line %d: job ci has a condition (if: %s), want none: it is the required check", l.n, l.value)
		}
	}
}
