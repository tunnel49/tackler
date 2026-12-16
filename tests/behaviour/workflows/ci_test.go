// Behaviour tests for .github/workflows/ci.yaml, one per scenario of the requirement "A
// maintenance pull request passes without the build and acceptance tests" in
// openspec/specs/state-maintenance/spec.md. The workflow is read as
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

// trackStep is the index of ci's step that decides the track (it runs cmd/ci-track).
func trackStep(t *testing.T, ss []step) int {
	t.Helper()
	return stepRunning(t, ss, "./cmd/ci-track")
}

// heavySteps are what ci's heavy steps run: the OpenSpec validation, the unit tests, the
// behaviour tests and actionlint.
var heavySteps = []string{"validate --all --strict", "go vet ./...", "go test ./tests/...", "actionlint@"}

// Scenario: The heavy steps run only on the normal track
func TestTheHeavyStepsRunOnlyOnTheNormalTrack(t *testing.T) {
	_, lines := read(t, ciWorkflow)
	ss := steps(lines)
	decide := trackStep(t, ss)
	if decide < 0 {
		t.FailNow()
	}
	if cond, ok := ss[decide].field("if"); ok {
		t.Errorf("the track's step (line %d) has a condition (if: %s), want none", ss[decide].start, cond)
	}
	want := "steps." + id(t, ss[decide]) + ".outputs.track != 'maintenance'"
	for _, heavy := range heavySteps {
		i := stepRunning(t, ss, heavy)
		if i < 0 {
			continue
		}
		if i < decide {
			t.Errorf("the step running %q (line %d) comes before the track's step (line %d)", heavy, ss[i].start, ss[decide].start)
		}
		cond, _ := ss[i].field("if")
		if got := strings.TrimSuffix(strings.TrimPrefix(expr(cond), "${{ "), " }}"); got != want {
			t.Errorf("the step running %q (line %d) has if: %q, want %q", heavy, ss[i].start, cond, want)
		}
	}
}

// Scenario: The commits reach the decision only through the environment
// (and the checkout holds the history the merge base needs: design.md, Decision 3.)
func TestTheCommitsReachTheDecisionOnlyThroughTheEnvironment(t *testing.T) {
	_, lines := read(t, ciWorkflow)
	ss := steps(lines)
	decide := trackStep(t, ss)
	if decide < 0 {
		t.FailNow()
	}
	env := ss[decide].entries("env")
	for name, want := range map[string]string{
		"BASE_SHA": "${{ github.event.pull_request.base.sha }}",
		"HEAD_SHA": "${{ github.event.pull_request.head.sha }}",
	} {
		if got := expr(env[name]); got != want {
			t.Errorf("the track's step has env %s: %q, want %q", name, env[name], want)
		}
	}
	if run, _ := ss[decide].field("run"); strings.Contains(run, "${{") {
		t.Errorf("the track's step's run: holds an expression: %q", run)
	}

	checkout := stepUsing(t, ss, "actions/checkout@")
	if checkout < 0 {
		t.FailNow()
	}
	if checkout > decide {
		t.Errorf("the checkout (line %d) comes after the track's step (line %d)", ss[checkout].start, ss[decide].start)
	}
	if depth, _ := ss[checkout].with("fetch-depth"); depth != "0" {
		t.Errorf("the checkout has fetch-depth: %q, want 0: the merge base of the pull request's commits must be in the history", depth)
	}
}

// Scenario: The comparison step in ci
// (spec plan-compare, Requirement "ci runs the comparison on a pull request's normal track".)
func TestTheComparisonStepInCi(t *testing.T) {
	_, lines := read(t, ciWorkflow)
	ss := steps(lines)
	decide := trackStep(t, ss)
	compare := stepRunning(t, ss, "./cmd/plan-compare")
	if decide < 0 || compare < 0 {
		t.FailNow()
	}
	if compare < decide {
		t.Errorf("the comparison (line %d) comes before the track's step (line %d)", ss[compare].start, ss[decide].start)
	}
	cond, _ := ss[compare].field("if")
	want := "github.event_name == 'pull_request' && steps." + id(t, ss[decide]) + ".outputs.track != 'maintenance'"
	if got := strings.TrimSuffix(strings.TrimPrefix(expr(cond), "${{ "), " }}"); got != want {
		t.Errorf("the comparison (line %d) has if: %q, want %q", ss[compare].start, cond, want)
	}
	env := ss[compare].entries("env")
	for name, want := range map[string]string{
		"BASE_SHA": "${{ github.event.pull_request.base.sha }}",
		"HEAD_SHA": "${{ github.event.pull_request.head.sha }}",
		"PR_TITLE": "${{ github.event.pull_request.title }}",
	} {
		if got := expr(env[name]); got != want {
			t.Errorf("the comparison has env %s: %q, want %q", name, env[name], want)
		}
	}
	if run, _ := ss[compare].field("run"); strings.Contains(run, "${{") {
		t.Errorf("the comparison's run: holds an expression (the title reaches it only through the environment): %q", run)
	}
	var perms []string
	for i, l := range lines {
		if l.key == "permissions" {
			perms = append(perms, strings.Join(permissionsOf(t, lines, i), "; "))
		}
	}
	if strings.Join(perms, " | ") != "contents: read" {
		t.Errorf("the workflow's permissions: blocks are %q, want only the workflow's contents: read", perms)
	}
}
