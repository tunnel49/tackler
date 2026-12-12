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
