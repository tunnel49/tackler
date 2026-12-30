// Behaviour tests for .github/workflows/ci.yaml, one per scenario of the requirement "A
// maintenance pull request passes without the build and acceptance tests" in
// openspec/specs/state-maintenance/spec.md. The workflow is read as
// text, with the line reader in lines_test.go.
package workflows_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const ciWorkflow = "ci.yaml"

// Scenario: ci runs for every pull request and on main
func TestCiRunsForEveryPullRequestAndOnMain(t *testing.T) {
	_, lines := read(t, ciWorkflow)
	on := topLevel(lines, "on")
	if on < 0 {
		on = topLevel(lines, `"on"`)
	}
	if on < 0 {
		t.Fatalf("no top-level `on:`")
	}
	onBlock := children(lines, on)
	if got := keys(direct(onBlock)); strings.Join(got, ",") != "merge_group,pull_request,push" {
		t.Errorf("`on:` holds %q, want exactly merge_group, pull_request and push", got)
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
			if value != "[main]" {
				t.Errorf("line %d: push branches are %s, want [main]", l.n, value)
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

// openSpecAction is what the step that validates the OpenSpec specs and changes uses.
const openSpecAction = "tunnel49/loom/.github/actions/openspec@main"

// heavySteps are what ci's heavy steps run or use: the OpenSpec validation, the unit tests, the
// behaviour tests and actionlint.
var heavySteps = []string{openSpecAction, "go vet ./...", "go test ./tests/...", "actionlint@"}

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
		find := stepRunning
		if heavy == openSpecAction {
			find = stepUsing
		}
		i := find(t, ss, heavy)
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

// Scenario: ci fails when it finds no tests
func TestCiFailsWhenItFindsNoTests(t *testing.T) {
	for _, tests := range []string{"go vet ./...", "go test ./tests/..."} {
		dir := t.TempDir() // a checkout with no Go package and no tests/
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/empty\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		// As GitHub runs a step (shell bash).
		cmd := exec.Command("bash", "-eo", "pipefail", "-c", script(t, ciWorkflow, "ci", tests))
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err == nil {
			t.Errorf("the step running %q succeeds with nothing to test:\n%s", tests, out)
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
