// Importing into stage 0 with real OpenTofu: `tofu import` evaluates the whole configuration
// against the state, so a for_each whose keys are unknown while an object is in no state (one
// over a resource) fails every import, whatever object is imported. The cut-over imports
// main's objects into an empty state one by one, so stage 0's for_each keys must be known
// before anything is in its state.
package stages_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// importInputs are the test inputs (as tofu/0-bootstrap/tests/*.tftest.hcl give them), with
// alert_email.
const importInputs = `seed_project        = "t49-seedaa"
seed_project_number = "123456789012"
state_bucket        = "t49-tackler-state-aaaaaa"
kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
state_keys = {
  "0-bootstrap" = "t49-st0aaa"
  "1-resman"    = "t49-st1aaa"
  "2-workloads" = "t49-st2aaa"
}
app_keys = {
  readonly = "t49-apprdo"
  repos    = "t49-apprep"
  labels   = "t49-applab"
  planning = "t49-applan"
}
repo            = "example/tackler"
repo_id         = "1001"
owner_id        = "2002"
org_id          = "100000000001"
billing_account = "AAAAAA-BBBBBB-CCCCCC"
alert_email     = "alerts@example.com"
`

// No spec scenario covers importing into stage 0 (the one-off that carries main's state entries
// over is still to come). Closest requirement: stage-code's "Kept objects are named from inputs,
// never anew": main's objects keep their addresses and are imported, not made again, which
// needs an import into an empty state to get past configuration evaluation.
func TestStage0ImportsIntoAnEmptyStatePastConfigurationEvaluation(t *testing.T) {
	t.Parallel()
	dir := buildTree(t, stageDir(t, "0-bootstrap"), t.TempDir(), "0-bootstrap")
	// An empty local state instead of the bucket: `tofu import` needs an initialized backend,
	// which `init -backend=false` doesn't give.
	if err := os.WriteFile(filepath.Join(dir, "backend_override.tf"), []byte("terraform {\n  backend \"local\" {}\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "inputs.tfvars"), []byte(importInputs), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, code := tofu(t, dir, tofuEnv(t, false), "init", "-input=false", "-no-color"); code != 0 {
		t.Fatalf("tofu init failed (exit %d):\n%s", code, out)
	}
	// Every proxy points at a closed port, so the provider's read fails at once and nothing
	// leaves. The provider is configured before the configuration is evaluated, so it needs a
	// token to get that far: a placeholder, not a Google credential.
	env := append(tofuEnv(t, true), "GOOGLE_OAUTH_ACCESS_TOKEN=not-a-token")
	out, code := tofu(t, dir, env, "import", "-input=false", "-no-color", "-var-file=inputs.tfvars", "google_folder.units", "folders/1")
	if code == 0 {
		t.Fatalf("tofu import succeeded with no reachable Google Cloud: the test can't tell what it reached:\n%s", out)
	}
	if strings.Contains(out, "Invalid for_each argument") {
		t.Errorf("importing into stage 0's empty state fails on a for_each unknown before apply:\n%s", out)
	}
	if !strings.Contains(out, "127.0.0.1:9") {
		t.Errorf("tofu import didn't get as far as reading the folder (through the closed proxy):\n%s", out)
	}
}
