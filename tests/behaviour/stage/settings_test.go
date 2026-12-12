package behaviour_test

// Behaviour tests of the settings a stage gets as OpenTofu inputs
// (openspec/changes/stage-0-inputs-reach-plan-and-apply/specs/stage-plan/spec.md).

import (
	"fmt"
	"strings"
	"testing"
)

// stage0Settings are "the stage 0 settings": a valid run's plus the five the bootstrap program
// prints or the runner sets.
func stage0Settings() map[string]string {
	return map[string]string{
		"SEED_PROJECT_NUMBER":        "123456789012",
		"ORG_ID":                     "111122223333",
		"BILLING_ACCOUNT":            "0A0A0A-1B1B1B-2C2C2C",
		"GITHUB_REPOSITORY_ID":       "987654321",
		"GITHUB_REPOSITORY_OWNER_ID": "12345678",
	}
}

// declaring is a variables.tf that declares the inputs names, as string variables.
func declaring(names ...string) string {
	var b strings.Builder
	for _, n := range names {
		fmt.Fprintf(&b, "variable %q {\n  type = string\n}\n\n", n)
	}
	return b.String()
}

// tableInputs are the inputs of the table in "A stage gets the settings it declares".
var tableInputs = []string{"seed_project", "seed_project_number", "state_bucket", "kms_key_ring",
	"org_id", "billing_account", "repo_id", "owner_id"}

// --- Requirement: A stage gets the settings it declares ---

// Scenario: Stage 0 gets its settings
func TestStage0GetsItsSettings(t *testing.T) {
	r := bootstrapRun
	r.env = stage0Settings()
	r.files = map[string]string{"tofu/0-bootstrap/variables.tf": declaring(tableInputs...)}
	res := startRO(t, r)
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	want := map[string]string{
		"seed_project":        seed,
		"seed_project_number": "123456789012",
		"state_bucket":        bucket,
		"kms_key_ring":        keyring,
		"org_id":              "111122223333",
		"billing_account":     "0A0A0A-1B1B1B-2C2C2C",
		"repo_id":             "987654321",
		"owner_id":            "12345678",
	}
	for _, c := range tofuCalls(t, res) {
		for name, value := range want {
			if v := c.Lookup("TF_VAR_" + name); len(v) != 1 || v[0] != value {
				t.Errorf("%s gets %s = %q, want only %q", c.Line(), name, v, value)
			}
		}
		keyInput(t, c, "state_keys", wantStateKeys)
		keyInput(t, c, "app_keys", wantAppKeys)
	}
}
