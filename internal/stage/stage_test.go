package stage_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/stage"
)

func TestWrongArgumentsPrintUsageAndExit2(t *testing.T) {
	for _, args := range [][]string{nil, {"plan"}, {"applies", "2-project-factory"}, {"plan", "2-project-factory", "x"}, {"plan", "-refresh=true"}, {"-h", "plan"}} {
		var out, errb bytes.Buffer
		if code := stage.Main(run.Exec{}, "", "", args, nil, &out, &errb); code != 2 || strings.TrimSpace(errb.String()) != "usage: stage plan <stage>" {
			t.Errorf("%q: %d %q", args, code, errb.String())
		}
	}
}

func valid() []string {
	return []string{"SEED_PROJECT=example-seed", "STATE_BUCKET=example-state",
		"KEYRING=projects/example-seed/locations/europe-north1/keyRings/example-ring",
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
	env := without(without(valid(), "STATE_BUCKET"), "KEYRING")
	code := stage.Main(run.Exec{}, "", "", []string{"plan", "2-project-factory"}, env, &out, &errb)
	if code != 1 || strings.TrimSpace(errb.String()) != "::error::missing settings: STATE_BUCKET, KEYRING" {
		t.Fatalf("%d %q", code, errb.String())
	}
}

// Scenario "The key ring is malformed" (stage-plan).
func TestAMalformedKeyRingIsNamedWithItsForm(t *testing.T) {
	for _, ring := range []string{"example-ring", "projects/p/locations/l/keyRings/r/cryptoKeys/k", "projects//locations/l/keyRings/r"} {
		var out, errb bytes.Buffer
		code := stage.Main(run.Exec{}, "", "", []string{"plan", "2-project-factory"}, append(valid(), "KEYRING="+ring), &out, &errb)
		if want := "::error::KEYRING must be projects/<project>/locations/<location>/keyRings/<ring>"; code != 1 || strings.TrimSpace(errb.String()) != want {
			t.Errorf("%s: %d %q", ring, code, errb.String())
		}
	}
}

// stage plan reads no state key setting.
func TestStagePlanNeedsNoStateKey(t *testing.T) {
	var out, errb bytes.Buffer
	stage.Main(run.Exec{}, "", "", []string{"plan", "9-none"}, valid(), &out, &errb)
	if strings.TrimSpace(errb.String()) != "::error::unknown stage 9-none" {
		t.Errorf("%q", errb.String())
	}
}

func runEnv() []string {
	return []string{"SEED_PROJECT=example-seed", "STATE_BUCKET=example-state", "GITHUB_OUTPUT=/dev/null",
		"KEYRING=projects/example-seed/locations/europe-north1/keyRings/example-ring",
		"GITHUB_STEP_SUMMARY=/dev/null", "GITHUB_RUN_ID=555",
		"GITHUB_SERVER_URL=https://github.com", "GITHUB_REPOSITORY=tunnel49/tackler", "GITHUB_REF=refs/heads/main"}
}

// Scenario: The run's number is missing or malformed
func TestTheRunsNumberIsChecked(t *testing.T) {
	for name, tc := range map[string]struct {
		env  []string
		want []string
	}{
		"missing":            {without(runEnv(), "GITHUB_RUN_ID"), []string{"GITHUB_RUN_ID"}},
		"letters":            {append(runEnv(), "GITHUB_RUN_ID=12a"), []string{"GITHUB_RUN_ID"}},
		"zero":               {append(runEnv(), "GITHUB_RUN_ID=0"), []string{"GITHUB_RUN_ID"}},
		"leading zero":       {append(runEnv(), "GITHUB_RUN_ID=0555"), []string{"GITHUB_RUN_ID"}},
		"with other problem": {append(without(runEnv(), "SEED_PROJECT"), "GITHUB_RUN_ID=0"), []string{"SEED_PROJECT", "GITHUB_RUN_ID"}},
	} {
		t.Run(name, func(t *testing.T) {
			var out, errb bytes.Buffer
			code := stage.Main(run.Exec{}, "", "", []string{"plan-run"}, tc.env, &out, &errb)
			lines := strings.Split(strings.TrimSuffix(errb.String(), "\n"), "\n")
			if code != 1 || len(lines) != 1 || !strings.HasPrefix(lines[0], "::error::") {
				t.Fatalf("%d %q", code, errb.String())
			}
			for _, w := range tc.want {
				if !strings.Contains(lines[0], w) {
					t.Errorf("%q does not name %s", lines[0], w)
				}
			}
		})
	}
}

// stage plan is not the Plan run: it doesn't need the run's number.
func TestStagePlanNeedsNoRunNumber(t *testing.T) {
	var out, errb bytes.Buffer
	stage.Main(run.Exec{}, "", "", []string{"plan", "9-none"}, valid(), &out, &errb)
	if strings.Contains(errb.String(), "GITHUB_") {
		t.Errorf("%q", errb.String())
	}
}
