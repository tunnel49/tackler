// Behaviour tests of spec state-maintenance (change maintenance-blocks) on the repository's
// stage code: the maintenance rules (internal/citrack, the check ci's maintenance track runs
// too) on tofu/, read as text, with no `tofu init`.
package stages_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/citrack"
)

// Scenario: The repository's stage code meets the rules
func TestTheRepositorysStageCodeMeetsTheRules(t *testing.T) {
	t.Parallel()
	problems, err := citrack.Check(root)
	if err != nil {
		t.Fatalf("the maintenance rules can't read tofu/: %v", err)
	}
	if len(problems) != 0 {
		t.Errorf("tofu/ breaks the maintenance rules:\n%s", strings.Join(problems, "\n"))
	}
	if _, err := os.Stat(filepath.Join(root, "tofu", "2-workloads", "moved.tf")); err == nil {
		t.Errorf("tofu/2-workloads/moved.tf still exists: its guidance belongs in tofu/2-workloads/maintenance.tf")
	}
}

// Scenario: A forgetting removed block plans with no lifecycle warning
// (real OpenTofu, a configuration of its own with one terraform_data resource: no provider to
// download, a local state.)
func TestAForgettingRemovedBlockPlansWithNoLifecycleWarning(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	env := tofuEnv(t, true)
	write := func(name, content string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must := func(args ...string) string {
		t.Helper()
		out, code := tofu(t, dir, env, append(args, "-no-color")...)
		if code != 0 {
			t.Fatalf("tofu %s exited %d, want 0:\n%s", strings.Join(args, " "), code, out)
		}
		return out
	}

	write("main.tf", "resource \"terraform_data\" \"kept\" {\n  input = \"kept\"\n}\n")
	must("init", "-input=false")
	must("apply", "-auto-approve", "-input=false")

	write("main.tf", "")
	write("maintenance.tf", `# 2026-12-14: kept is managed by hand from now on
removed {
  from = terraform_data.kept
  lifecycle {
    destroy = false
  }
}
`)
	out := must("plan", "-input=false", "-out=forget")
	if strings.Contains(out, "Missing lifecycle from the removed block") {
		t.Errorf("the plan shows the missing-lifecycle warning:\n%s", out)
	}
	shown, code := tofu(t, dir, env, "show", "-json", "forget")
	if code != 0 {
		t.Fatalf("tofu show -json exited %d:\n%s", code, shown)
	}
	var plan struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Change  struct {
				Actions []string `json:"actions"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal([]byte(shown), &plan); err != nil {
		t.Fatalf("tofu show -json: %v\n%s", err, shown)
	}
	if len(plan.ResourceChanges) != 1 || plan.ResourceChanges[0].Address != "terraform_data.kept" ||
		strings.Join(plan.ResourceChanges[0].Change.Actions, ",") != "forget" {
		t.Errorf("the plan's changes are %+v, want terraform_data.kept forgotten (actions [forget]) and nothing destroyed", plan.ResourceChanges)
	}
}
