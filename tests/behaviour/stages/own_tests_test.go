// The stages' own tests: tofu/<stage>/tests/*.tftest.hcl, the mechanics a stage's design asks
// for (such as its inputs' validations; openspec/changes/archive/2026-12-12-stage-0-access/design.md, Decision 3),
// next to the stage's code. Not spec scenarios: they run here only because this harness has
// tofu, the plugin cache and the test encryption. Each file runs with stand-in providers, in a
// temporary copy of the stage and config/, like a scenario.
package stages_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStagesOwnTests(t *testing.T) {
	t.Parallel()
	for _, stage := range []string{"0-bootstrap"} {
		files, _ := filepath.Glob(filepath.Join(stageDir(t, stage), "tests", "*.tftest.hcl"))
		if len(files) == 0 {
			t.Fatalf("tofu/%s/tests/ has no .tftest.hcl: the stage's inputs are untested", stage)
		}
		for _, f := range files {
			file := filepath.Base(f)
			t.Run(stage+"/"+file, func(t *testing.T) {
				t.Parallel()
				dir := buildTree(t, stageDir(t, stage), t.TempDir(), stage)
				initialized := initStage(t, stage)
				if err := copyDir(filepath.Join(initialized, ".terraform"), filepath.Join(dir, ".terraform"), true); err != nil {
					t.Fatalf("copy the initialized .terraform/: %v", err)
				}
				lock, err := os.ReadFile(filepath.Join(initialized, ".terraform.lock.hcl"))
				if err != nil {
					t.Fatalf("tofu init wrote no lock file: %v", err)
				}
				if err := os.WriteFile(filepath.Join(dir, ".terraform.lock.hcl"), lock, 0o644); err != nil {
					t.Fatal(err)
				}
				out, code := tofu(t, dir, tofuEnv(t, true), "test", "-no-color", "-filter=tests/"+file)
				if code != 0 {
					t.Fatalf("tofu/%s/tests/%s failed (exit %d):\n%s", stage, file, code, out)
				}
			})
		}
	}
}
