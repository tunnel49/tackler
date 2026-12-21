// Behaviour tests for .github/workflows/sweep-branches.yaml, one per scenario of the
// requirement "The sweep workflow runs after every merge and only runs the command" in
// openspec/specs/branch-sweep/spec.md. The workflow is read as text, with the line reader in
// lines_test.go.
package workflows_test

import (
	"strings"
	"testing"
)

const sweepWorkflow = "sweep-branches.yaml"

// block is the lines inside the block that starts at line l.
func blockOf(lines []line, l line) []line {
	for i := range lines {
		if lines[i].n == l.n {
			return children(lines, i)
		}
	}
	return nil
}

// Scenario: The sweep runs after a merge, daily and by hand
func TestTheSweepRunsAfterAMergeDailyAndByHand(t *testing.T) {
	_, lines := read(t, sweepWorkflow)
	on := topLevel(lines, "on")
	if on < 0 {
		t.Fatal("no on:")
	}
	triggers := direct(children(lines, on))
	if got := strings.Join(keys(triggers), ","); got != "push,schedule,workflow_dispatch" {
		t.Errorf("triggers %s, want push, schedule and workflow_dispatch", got)
	}
	for _, tr := range triggers {
		inside := blockOf(lines, tr)
		switch tr.key {
		case "push":
			var branches []string
			for i, l := range inside {
				if l.key == "branches" {
					if l.value != "" {
						branches = append(branches, strings.Trim(l.value, "[] "))
					}
					for _, b := range direct(inside[i+1:]) {
						if !b.item || b.indent <= l.indent {
							break
						}
						branches = append(branches, b.text)
					}
				} else if l.indent == inside[0].indent {
					t.Errorf("push has %s, want only branches", l.key)
				}
			}
			if strings.Join(branches, ",") != "main" {
				t.Errorf("push runs on branches %v, want main only", branches)
			}
		case "schedule":
			if len(inside) == 0 || !strings.Contains(inside[0].text, "cron") {
				t.Errorf("schedule has no cron: %v", inside)
			}
		case "workflow_dispatch":
			if len(inside) != 0 {
				t.Errorf("workflow_dispatch has %v, want no input", keys(inside))
			}
		}
	}
}

// Scenario: The sweep job holds only what it needs (pull-requests: read: the first live sweep,
// run 50792707073, got 403 listing the pull requests without it)
func TestTheSweepJobHoldsOnlyWhatItNeeds(t *testing.T) {
	_, lines := read(t, sweepWorkflow)
	perms := topLevel(lines, "permissions")
	if perms < 0 || strings.Join(texts(children(lines, perms)), ",") != "contents: read" {
		t.Errorf("the workflow's permissions are not contents: read alone")
	}
	jobs := topLevel(lines, "jobs")
	if jobs < 0 || len(direct(children(lines, jobs))) != 1 {
		t.Fatal("want one job")
	}
	name := direct(children(lines, jobs))[0].key
	j := job(t, lines, name)
	var perm, group, cancel string
	for _, l := range direct(j) {
		inside := blockOf(lines, l)
		switch l.key {
		case "permissions":
			perm = strings.Join(texts(inside), ",")
		case "concurrency":
			for _, c := range inside {
				switch c.key {
				case "group":
					group = c.value
				case "cancel-in-progress":
					cancel = c.value
				}
			}
		}
	}
	if perm != "contents: write,pull-requests: read" {
		t.Errorf("the job's permissions are %q, want contents: write and pull-requests: read alone", perm)
	}
	if group == "" || (cancel != "" && cancel != "false") {
		t.Errorf("concurrency group %q, cancel-in-progress %q: want a group that doesn't cancel", group, cancel)
	}
	ss := steps(lines)
	if len(ss) != 3 {
		t.Fatalf("%d steps, want the checkout, the toolchain and the sweep", len(ss))
	}
	if uses, _ := ss[0].field("uses"); !strings.HasPrefix(uses, "actions/checkout@") {
		t.Errorf("step 1 is %q, want the checkout", uses)
	}
	if kept, _ := ss[0].with("persist-credentials"); kept != "false" {
		t.Errorf("the checkout keeps its credentials (persist-credentials %q)", kept)
	}
	if uses, _ := ss[1].field("uses"); uses != "./.github/actions/install-toolchain" {
		t.Errorf("step 2 is %q, want the toolchain", uses)
	}
	if run, _ := ss[2].field("run"); strings.TrimSpace(run) != "go run ./cmd/sweep-branches" {
		t.Errorf("step 3 runs %q, want go run ./cmd/sweep-branches", run)
	}
	env := ss[2].entries("env")
	if expr(env["GITHUB_TOKEN"]) != "${{ github.token }}" || len(env) != 1 {
		t.Errorf("step 3's env is %v, want GITHUB_TOKEN set to the job's token alone", env)
	}
}

func texts(ls []line) []string {
	var out []string
	for _, l := range ls {
		out = append(out, l.text)
	}
	return out
}
