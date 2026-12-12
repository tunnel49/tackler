// Mechanics of the harness itself (openspec/changes/archive/2026-12-12-stage-0-declares-its-bootstrap/design.md,
// Decision 5): a targeted scenario file's marker is replaced with the copied stage's bootstrap
// set. Left in place, the marker targets a resource no stage has and plans nothing, so a
// targeted scenario would check nothing.
package stages_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareWritesTheBootstrapSetIntoATargetedScenario(t *testing.T) {
	t.Parallel()
	dir := prepare(t, scenario{
		name:  "Plan's identities and access are in the bootstrap set",
		stage: "0-bootstrap",
		file:  "bootstrap-plan-access.tftest.hcl",
	})
	body, err := os.ReadFile(filepath.Join(dir, "tests", "bootstrap-plan-access.tftest.hcl"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "BOOTSTRAP_TARGETS") {
		t.Errorf("the copied scenario file still holds the marker %q", bootstrapTargetsMarker)
	}
	targets := bootstrapTargets(t, filepath.Join(dir, "bootstrap.targets"))
	if len(targets) == 0 {
		t.Fatal("the copied stage's bootstrap.targets holds no address")
	}
	want := "target = [" + strings.Join(targets, ", ") + "]"
	if !strings.Contains(string(body), want) {
		t.Errorf("the copied scenario file doesn't hold %q:\n%s", want, body)
	}
}

func TestPrepareWritesTheCopiedStagesBootstrapSet(t *testing.T) {
	t.Parallel()
	// The set comes from the stage copy the scenario runs on, so a scenario that plants its own
	// bootstrap.targets runs with it: here, a copy with one line added.
	tree := t.TempDir()
	src := filepath.Join(tree, "src")
	copyTree(t, stageDir(t, "0-bootstrap"), src)
	f := filepath.Join(src, "bootstrap.targets")
	data, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(f, append(data, []byte("# a comment\n\ngoogle_folder.units # trailing\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	body := []byte("run \"x\" {\n  plan_options {\n    " + bootstrapTargetsMarker + "\n  }\n}\n")
	got, err := withBootstrapTargets(body, src)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(got), ", google_folder.units]") || strings.Contains(string(got), "#") {
		t.Errorf("the bootstrap set written is not the copy's, without comments:\n%s", got)
	}
}

func TestPrepareRefusesAnEmptyBootstrapSet(t *testing.T) {
	t.Parallel()
	src := t.TempDir()
	if err := os.WriteFile(filepath.Join(src, "bootstrap.targets"), []byte("# nothing\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := withBootstrapTargets([]byte(bootstrapTargetsMarker), src); err == nil {
		t.Error("an empty bootstrap set was written into the scenario: it would target nothing")
	}
}

func TestPrepareLeavesAnUntargetedScenarioAsItIs(t *testing.T) {
	t.Parallel()
	body := []byte("run \"x\" {\n  command = plan\n}\n")
	got, err := withBootstrapTargets(body, t.TempDir())
	if err != nil || string(got) != string(body) {
		t.Errorf("an untargeted scenario was changed (err %v):\n%s", err, got)
	}
}
