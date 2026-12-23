package appmodules_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/appmodules"
)

// The rule Plan leaves modules out by (change app-blocked-modules, design.md Decision 1).
func TestBlockedBy(t *testing.T) {
	for role, want := range map[string][]string{
		"readonly": {"labels", "planning", "repos"},
		"labels":   {"labels"},
		"repos":    {"repos"},
		"signin":   nil,
	} {
		if got := appmodules.BlockedBy(role); !slices.Equal(got, want) {
			t.Errorf("BlockedBy(%q) = %q, want %q", role, got, want)
		}
	}
}

// The table (design.md of apply-credentials-for-stage-2, Decision 4).
func TestTheModuleTable(t *testing.T) {
	var got []string
	for _, m := range appmodules.Credentialed {
		got = append(got, m.Module+" "+m.Input+" "+m.App)
	}
	want := []string{
		"labels TF_VAR_token_labels labels",
		"planning TF_VAR_token_planning planning",
		"repos TF_VAR_token_repos repos",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("table:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
