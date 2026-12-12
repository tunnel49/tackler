package bootstrap_test

import (
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

// Scenario: Minimal access is left as it is (design.md Decision 6: main's ending for no changes).
func TestEndingNoChanges(t *testing.T) {
	for _, preview := range []bool{false, true} {
		if got, want := bootstrap.Ending(0, preview), "No changes: everything already matches."; got != want {
			t.Errorf("Ending(0, %v) = %q, want %q", preview, got, want)
		}
	}
}

// Scenario: The preview lists the removals (design.md Decision 6: main's preview ending).
func TestEndingPreview(t *testing.T) {
	if got, want := bootstrap.Ending(23, true), "23 changes to make. Run it again without PLAN=1 to make them."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Scenario: A run prints what the preview showed (design.md Decision 6: main's run ending).
func TestEndingRun(t *testing.T) {
	if got, want := bootstrap.Ending(23, false), "23 changes made."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
