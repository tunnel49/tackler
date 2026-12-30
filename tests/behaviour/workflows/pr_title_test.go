// Behaviour tests for .github/workflows/pr-title.yaml and .github/pull_request_template.md, one
// per scenario of openspec/specs/pull-request-description/spec.md. The workflow is read as text,
// with the line reader in lines_test.go.
package workflows_test

import (
	"os"
	"path/filepath"
	"regexp"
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
	if got := strings.Join(keys(triggers), ","); got != "merge_group,pull_request" {
		t.Fatalf("triggers %s, want merge_group and pull_request alone", got)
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

// Scenario: The check can only read
func TestTheCheckCanOnlyRead(t *testing.T) {
	_, lines := read(t, prTitleWorkflow)
	perms := topLevel(lines, "permissions")
	if perms < 0 {
		t.Fatal("no permissions:, so the token has the repository's default ones")
	}
	if got := strings.Join(keys(children(lines, perms)), ","); got != "issues,pull-requests" {
		t.Errorf("permissions for %s, want issues and pull-requests alone", got)
	}
	for _, p := range children(lines, perms) {
		if p.value != "read" {
			t.Errorf("%s: %s, want read", p.key, p.value)
		}
	}
	for _, l := range lines {
		if l.key == "secrets" || strings.Contains(l.text, "secrets.") {
			t.Errorf("line %d passes a secret: %s", l.n, l.text)
		}
	}
}

// Scenario: The template has the check's headings
func TestTheTemplateHasTheChecksHeadings(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", ".github", "pull_request_template.md"))
	if err != nil {
		t.Fatal(err)
	}
	// Comments aren't shown in the description.
	text := regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAllString(string(raw), "")
	var headings []string
	for _, l := range strings.Split(text, "\n") {
		if strings.HasPrefix(l, "#") {
			headings = append(headings, l)
		}
	}
	if got, want := strings.Join(headings, ","), "## What,## Why,## How,## Testing,## Risks / follow-ups"; got != want {
		t.Errorf("headings %s, want %s", got, want)
	}
	if !strings.HasPrefix(strings.TrimSpace(text), "## What\n") {
		t.Error("something is shown before ## What")
	}
	if !strings.HasSuffix(strings.TrimRight(text, "\n"), "\n\nCloses #") {
		t.Error("the last paragraph isn't `Closes #`")
	}
}
