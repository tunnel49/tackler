// Behaviour tests for .github/workflows/pr-title.yaml and .github/pull_request_template.md, one
// per scenario of openspec/specs/pull-request-description/spec.md. The workflow is read as text,
// with the line reader in lines_test.go.
package workflows_test

import (
	"strings"
	"testing"
)

const prTitleWorkflow = "pr-title.yaml"

// Scenario: The check follows the title and description
func TestTheCheckFollowsTheTitleAndDescription(t *testing.T) {
	_, lines := read(t, prTitleWorkflow)
	on := topLevel(lines, "on")
	if on < 0 {
		t.Fatal("no on:")
	}
	triggers := direct(children(lines, on))
	if got := strings.Join(keys(triggers), ","); got != "pull_request" {
		t.Fatalf("triggers %s, want pull_request alone", got)
	}
	filters := blockOf(lines, triggers[0])
	if got := strings.Join(texts(filters), ","); got != "types: [opened, edited, synchronize, reopened]" {
		t.Errorf("pull_request has %q, want only the types opened, edited, synchronize and reopened", got)
	}

	// GitHub names the check `<this job> / <the called workflow's job>`.
	jobs := topLevel(lines, "jobs")
	if jobs < 0 {
		t.Fatal("no jobs:")
	}
	if got := strings.Join(keys(direct(children(lines, jobs))), ","); got != "pr-title" {
		t.Fatalf("jobs %s, want pr-title alone", got)
	}
	got := strings.Join(texts(direct(job(t, lines, "pr-title"))), ",")
	if want := "uses: tunnel49/loom/.github/workflows/pr-title.yaml@main"; got != want {
		t.Errorf("the job has %q, want only %q", got, want)
	}
}
