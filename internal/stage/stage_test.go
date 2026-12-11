package stage_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

func TestWrongArgumentsPrintUsageAndExit2(t *testing.T) {
	for _, args := range [][]string{nil, {"plan"}, {"apply", "1-resman"}, {"plan", "1-resman", "x"}, {"plan", "-refresh=true"}, {"-h", "plan"}} {
		var out, errb bytes.Buffer
		if code := stage.Main(args, nil, &out, &errb); code != 2 || strings.TrimSpace(errb.String()) != "usage: stage plan <stage>" {
			t.Errorf("%q: %d %q", args, code, errb.String())
		}
	}
}

func valid() []string {
	return []string{"SEED_PROJECT=example-seed", "STATE_BUCKET=example-state",
		"STATE_KEY=projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/example-key",
		"GITHUB_OUTPUT=/dev/null", "GITHUB_STEP_SUMMARY=/dev/null"}
}

func without(env []string, name string) []string {
	var out []string
	for _, kv := range env {
		if !strings.HasPrefix(kv, name+"=") {
			out = append(out, kv)
		}
	}
	return out
}

func TestMissingSettingsAreNamedTogether(t *testing.T) {
	var out, errb bytes.Buffer
	env := without(without(valid(), "STATE_BUCKET"), "STATE_KEY")
	code := stage.Main([]string{"plan", "1-resman"}, env, &out, &errb)
	if code != 1 || !strings.HasPrefix(errb.String(), "::error::") || !strings.Contains(errb.String(), "STATE_BUCKET") || !strings.Contains(errb.String(), "STATE_KEY") {
		t.Fatalf("%d %q", code, errb.String())
	}
}
