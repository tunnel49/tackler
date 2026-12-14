// Behaviour tests for change summaries-in-the-log (openspec/specs/run-log/spec.md,
// openspec/changes/archive/2026-12-14-summaries-in-the-log): the App import's run page is in the log too, as plain text lines.
package appimport_test

import (
	"regexp"
	"strings"
	"testing"
)

// --- Requirement: Everything on a run's summary is also in its log ---

// Scenario: The App import's page is in the log
func TestTheAppImportsPageIsInTheLog(t *testing.T) {
	res, _ := runImport(t, importRun{})
	if res.Code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
	slug := labelsName(t)
	lines := map[string]bool{}
	for _, l := range strings.Split(res.Stdout, "\n") {
		lines[strings.TrimSpace(l)] = true
	}
	for _, w := range []string{
		slug + ": key imported",
		"The private key is now version 1 of Cloud KMS key " + keyName + " (label tackler-role=app-labels). It was never stored in GitHub.",
		"1. Install the App on all repositories: https://github.com/apps/" + slug + "/installations/new",
		"2. Add the file config/github/apps/labels.client-id holding " + clientID + " (in a PR).",
	} {
		if !lines[w] {
			t.Errorf("the log has no line %q\nlog:\n%s", w, res.Stdout)
		}
	}
	markdown := regexp.MustCompile("^\\s*(#{1,6} |```|\\|)")
	for _, l := range strings.Split(res.Stdout, "\n") {
		if markdown.MatchString(l) {
			t.Errorf("the log holds the Markdown line %q, want plain text", l)
		}
	}
}
