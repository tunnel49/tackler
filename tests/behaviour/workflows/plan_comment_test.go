// Behaviour tests for the job comment of .github/workflows/plan.yaml, one per scenario of the
// requirement "The plan is shown on the pull request" in openspec/specs/plan-run/spec.md. The
// job's shell is run as the runner does, with a stand-in gh first on PATH.
package workflows_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Scenario: The comment job runs apart from the planned code
func TestTheCommentJobRunsApartFromThePlannedCode(t *testing.T) {
	_, lines := read(t, planWorkflow)
	comment := job(t, lines, "comment")
	top := map[string]string{}
	for i, l := range comment {
		if l.key == "uses" || l.key == "environment" {
			t.Errorf("line %d: the job comment has %s", l.n, l.text)
		}
		if l.indent == comment[0].indent {
			top[l.key] = l.value
			if l.key == "permissions" {
				if got := direct(children(comment, i)); len(got) != 1 || got[0].text != "pull-requests: write" {
					t.Errorf("line %d: the job comment's permissions are %v, want only pull-requests: write", l.n, got)
				}
			}
		}
	}
	if _, ok := top["permissions"]; !ok {
		t.Error("the job comment has no permissions: of its own")
	}
	if top["needs"] != "plan" {
		t.Errorf("the job comment needs %q, want plan", top["needs"])
	}
	if want := "${{ !cancelled() && github.ref != 'refs/heads/main' }}"; top["if"] != want {
		t.Errorf("the job comment has if: %q, want %q", top["if"], want)
	}
	n := 0
	for _, l := range lines {
		if l.key == "pull-requests" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d lines give access to pull requests, want only the job comment's", n)
	}
}

// Scenario: One comment, updated on each push
func TestOneCommentUpdatedOnEachPush(t *testing.T) {
	r := comment(t, "success", summaryOf(t, "## Stage 2-github\n\n@@plan@@ `x` $HOME\n\n## Stage to apply: 2-github\n\nPlan ID: 9:ab\n"), "7")
	if len(r.comments) != 1 {
		t.Fatalf("gh commented %d times, want once: %q", len(r.comments), r.comments)
	}
	// gh edits this job's own last comment, and writes one when there is none.
	if want := "pr comment 7 --edit-last --create-if-none --body-file "; !strings.HasPrefix(r.comments[0], want) {
		t.Errorf("gh %q, want %q…", r.comments[0], want)
	}
	for _, want := range []string{planned, "https://github.example/o/r/actions/runs/9", "@@plan@@ `x` $HOME", "Plan ID: 9:ab"} {
		if !strings.Contains(r.body, want) {
			t.Errorf("the comment lacks %q:\n%s", want, r.body)
		}
	}
	if !strings.Contains(r.list, "--head feat/x ") || !strings.Contains(r.list, "--state open ") || !strings.Contains(r.list, planned) {
		t.Errorf("gh %q, want the open pull requests of feat/x at %s", r.list, planned)
	}
}

// Scenario: The merge queue's plan is shown on its pull request
func TestTheMergeQueuesPlanIsShownOnItsPullRequest(t *testing.T) {
	r := comment(t, "success", "Plan ID: 9:ab", "", "GITHUB_EVENT_NAME=merge_group", "GITHUB_REF_NAME=gh-readonly-queue/main/pr-7-0123abcd")
	if len(r.comments) != 1 || !strings.HasPrefix(r.comments[0], "pr comment 7 --edit-last --create-if-none --body-file ") {
		t.Fatalf("gh commented %q, want once on pull request 7", r.comments)
	}
	if !strings.Contains(r.body, planned) || !strings.Contains(r.body, "Plan ID: 9:ab") {
		t.Errorf("the comment lacks the queue's commit or its plan ID:\n%s", r.body)
	}
}

// Scenario: The Plan failed
func TestAFailedPlanShowsNoPlanID(t *testing.T) {
	r := comment(t, "failure", "Plan ID: 9:ab", "7")
	if !strings.Contains(r.body, "failed") || !strings.Contains(r.body, "https://github.example/o/r/actions/runs/9") {
		t.Errorf("the comment doesn't say that the Plan failed, with a link to it:\n%s", r.body)
	}
	if strings.Contains(r.body, "9:ab") {
		t.Errorf("the comment holds the run page's text:\n%s", r.body)
	}
}

// Scenario: No open pull request at the planned commit
func TestNoPullRequestNoComment(t *testing.T) {
	if r := comment(t, "success", "Plan ID: 9:ab", ""); len(r.comments) != 0 {
		t.Errorf("gh commented: %q", r.comments)
	}
}

// Scenario: A plan too long for a comment
func TestAPlanTooLongForAComment(t *testing.T) {
	got := summaryOf(t, "## Stage 2-github\n\n"+strings.Repeat("a line of the plan\n", 4000)+"\n## Stage to apply: 2-github\n\nPlan ID: 9:ab\n")
	if strings.Contains(got, "a line of the plan") || !strings.Contains(got, "too long") || !strings.Contains(got, "## Stage to apply: 2-github") || !strings.Contains(got, "Plan ID: 9:ab") {
		t.Errorf("handed on %d bytes, want that the plan is too long and the text from Stage to apply on:\n%.300s", len(got), got)
	}
}

const planned = "0123456789abcdef0123456789abcdef01234567"

// script is the shell of the one step of a workflow's job whose run: contains command.
func script(t *testing.T, workflow, jobName, command string) string {
	t.Helper()
	text, lines := read(t, workflow)
	ss := steps(job(t, lines, jobName))
	at := stepRunning(t, ss, command)
	if at < 0 {
		t.FailNow()
	}
	raw := strings.Split(text, "\n")
	for _, l := range ss[at].lines {
		if l.key != "run" {
			continue
		}
		if l.value != "|" {
			t.Fatalf("line %d: run: isn't a block", l.n)
		}
		var b strings.Builder
		for _, r := range raw[l.n:] {
			if strings.TrimSpace(r) != "" && len(r)-len(strings.TrimLeft(r, " ")) <= l.indent {
				break
			}
			b.WriteString(strings.TrimPrefix(r, strings.Repeat(" ", l.indent+2)) + "\n")
		}
		return b.String()
	}
	t.Fatal("the step has no run:")
	return ""
}

// bash runs a step's shell as the runner does, in dir, with the stand-ins in dir/bin first on PATH.
func bash(t *testing.T, dir, script string, env ...string) {
	t.Helper()
	cmd := exec.Command("bash", "-e", "-c", script)
	cmd.Dir = dir
	cmd.Env = append([]string{"PATH=" + filepath.Join(dir, "bin") + ":" + os.Getenv("PATH")}, env...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("the step fails: %v\n%s", err, out)
	}
}

func standIn(t *testing.T, dir, name, shell string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "bin", name), []byte("#!/bin/sh\n"+shell), 0o755); err != nil {
		t.Fatal(err)
	}
}

func contents(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(data)
}

// summaryOf is what the step that plans hands on to the job comment when the command, a
// stand-in here, wrote page on the run page.
func summaryOf(t *testing.T, page string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "page"), []byte(page), 0o644); err != nil {
		t.Fatal(err)
	}
	standIn(t, dir, "go", `cat page >> "$GITHUB_STEP_SUMMARY"`+"\n")
	bash(t, dir, script(t, planWorkflow, "plan", "stage plan-run"), "GITHUB_STEP_SUMMARY="+filepath.Join(dir, "summary"), "GITHUB_OUTPUT="+filepath.Join(dir, "output"))
	head, rest, _ := strings.Cut(contents(t, filepath.Join(dir, "output")), "\n")
	end, ok := strings.CutPrefix(head, "summary<<")
	value, _, closed := strings.Cut(rest, "\n"+end+"\n")
	if !ok || !closed {
		t.Fatalf("the step hands on no summary: %q", head)
	}
	return value
}

type commented struct {
	list     string   // gh's arguments when it lists pull requests
	comments []string // its arguments for each comment
	body     string   // the last comment's text
}

// comment runs the job comment after a job plan with this result and summary, while gh lists
// the pull requests prs, on a push to feat/x unless env says otherwise.
func comment(t *testing.T, result, summary, prs string, env ...string) commented {
	t.Helper()
	dir := t.TempDir()
	standIn(t, dir, "gh", `case "$2" in
list) echo "$* " >> list; [ -z "$PRS" ] || echo "$PRS" ;;
comment) echo "$*" >> comments; for f; do :; done; cp "$f" body ;;
*) exit 1 ;;
esac
`)
	bash(t, dir, script(t, planWorkflow, "comment", "gh pr comment"), append([]string{
		"PRS=" + prs, "RESULT=" + result, "SUMMARY=" + summary, "GITHUB_SHA=" + planned, "GITHUB_REF_NAME=feat/x",
		"GITHUB_EVENT_NAME=push", "GITHUB_SERVER_URL=https://github.example", "GITHUB_REPOSITORY=o/r", "GITHUB_RUN_ID=9"}, env...)...)
	r := commented{list: contents(t, filepath.Join(dir, "list")), body: contents(t, filepath.Join(dir, "body"))}
	if c := strings.TrimSpace(contents(t, filepath.Join(dir, "comments"))); c != "" {
		r.comments = strings.Split(c, "\n")
	}
	return r
}
