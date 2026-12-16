package stage_test

// Unit tests of the mechanics in design.md of missing-app-blocks-only-its-modules, Decision 2:
// how Plan lists an App key's versions.

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

// Scenario: Stage 2 reads only the App keys' versions (the listing reads the versions' states
// of one key, named by its own ID beside the ring, its location and project).
func TestVersionsArgs(t *testing.T) {
	got := strings.Join(stage.VersionsArgs(ring, "app-labels"), " ")
	want := "kms keys versions list --key=app-labels --keyring=example-ring --location=europe-north1 --project=example-seed --format=value(state)"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
