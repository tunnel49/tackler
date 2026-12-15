package stage_test

import (
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

// The rule Plan leaves modules out by (change app-blocked-modules, design.md Decision 1).
func TestBlockedBy(t *testing.T) {
	for role, want := range map[string][]string{
		"readonly": {"labels", "planning", "repos"},
		"labels":   {"labels"},
		"repos":    {"repos"},
		"signin":   nil,
	} {
		if got := stage.BlockedBy(role); !slices.Equal(got, want) {
			t.Errorf("BlockedBy(%q) = %q, want %q", role, got, want)
		}
	}
}
