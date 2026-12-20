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
		"GITHUB_STEP_SUMMARY=/dev/null", "GITHUB_RUN_ID=555", "GITHUB_SHA=aaaabbbbccccddddeeeeffff0000111122223333",
		"GITHUB_SERVER_URL=https://github.com", "GITHUB_REPOSITORY=tunnel49/tackler"}
}

// Scenario: The run's number or commit is missing or malformed
func TestTheRunsNumberAndCommitAreChecked(t *testing.T) {
	for name, tc := range map[string]struct {
		env  []string
		want []string
	}{
		"both missing":       {without(without(runEnv(), "GITHUB_RUN_ID"), "GITHUB_SHA"), []string{"GITHUB_RUN_ID", "GITHUB_SHA"}},
		"letters":            {append(without(runEnv(), "GITHUB_SHA"), "GITHUB_RUN_ID=12a"), []string{"GITHUB_RUN_ID", "GITHUB_SHA"}},
		"zero":               {append(runEnv(), "GITHUB_RUN_ID=0"), []string{"GITHUB_RUN_ID"}},
		"leading zero":       {append(runEnv(), "GITHUB_RUN_ID=0555"), []string{"GITHUB_RUN_ID"}},
		"a branch":           {append(runEnv(), "GITHUB_SHA=main"), []string{"GITHUB_SHA"}},
		"upper case":         {append(runEnv(), "GITHUB_SHA=AAAABBBBCCCCDDDDEEEEFFFF0000111122223333"), []string{"GITHUB_SHA"}},
		"39 digits":          {append(runEnv(), "GITHUB_SHA=aaaabbbbccccddddeeeeffff000011112222333"), []string{"GITHUB_SHA"}},
		"with other problem": {append(without(runEnv(), "SEED_PROJECT"), "GITHUB_SHA=main"), []string{"SEED_PROJECT", "GITHUB_SHA"}},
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

// Scenario: The run's number or commit is missing or malformed (a SHA-256 repository's commit)
func TestA64DigitCommitIsACommit(t *testing.T) {
	var out, errb bytes.Buffer
	env := append(runEnv(), "GITHUB_SHA="+strings.Repeat("ab", 32))
	// With every setting good, the run goes on to the first stage, whose directory is missing here.
	stage.Main(run.Exec{}, "", "", []string{"plan-run"}, env, &out, &errb)
	if strings.Contains(errb.String(), "GITHUB_SHA") || !strings.Contains(errb.String(), "unknown stage 0-bootstrap") {
		t.Errorf("%q", errb.String())
	}
}

// stage plan is not the Plan run: it needs neither the run's number nor its commit.
func TestStagePlanNeedsNoRunNumberOrCommit(t *testing.T) {
	var out, errb bytes.Buffer
	stage.Main(run.Exec{}, "", "", []string{"plan", "9-none"}, append(valid(), "GITHUB_SHA=main"), &out, &errb)
	if strings.Contains(errb.String(), "GITHUB_") {
		t.Errorf("%q", errb.String())
	}
}
