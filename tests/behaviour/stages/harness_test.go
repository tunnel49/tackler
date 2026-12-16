// Mechanics of the harness itself (openspec/changes/archive/2026-12-12-stage-0-declares-its-bootstrap/design.md,
// Decision 5): a targeted scenario file's marker is replaced with the copied stage's bootstrap
// set. Left in place, the marker targets a resource no stage has and plans nothing, so a
// targeted scenario would check nothing.
package stages_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/providerbuild"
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

// A scenario's own dataset replaces the copy's config/gcp/org-setup/ whole: a file of the
// repository's that the scenario's lacks (here, an org policy file) is not left behind.
func TestPrepareReplacesTheOrgSetupDatasetWithTheScenarios(t *testing.T) {
	t.Parallel()
	dir := prepare(t, scenario{
		name:     "Configured group roles are granted to the group",
		stage:    "0-bootstrap",
		file:     "group-roles.tftest.hcl",
		orgSetup: "group-roles",
	})
	copied := filepath.Join(dir, "..", "..", "config", "gcp", "org-setup")
	want := filepath.Join("0-bootstrap", datasetsDir, "group-roles")
	var got, wanted []string
	for _, d := range []struct {
		root  string
		files *[]string
	}{{copied, &got}, {want, &wanted}} {
		err := filepath.WalkDir(d.root, func(path string, e fs.DirEntry, err error) error {
			if err != nil || e.IsDir() {
				return err
			}
			rel, _ := filepath.Rel(d.root, path)
			*d.files = append(*d.files, filepath.ToSlash(rel))
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(got, wanted) {
		t.Errorf("the copy's config/gcp/org-setup/ holds %v, want the scenario's dataset %v", got, wanted)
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

// The CLI configuration the harness gives a stage that uses Tackler's provider: locally the
// registry is blocked and hashicorp/* comes from the filesystem mirror the caller's
// TF_CLI_CONFIG_FILE names, so that mirror must be kept beside the harness's own; with no such
// configuration (CI) everything but Tackler's provider goes direct.
func TestHarnessConfigurationKeepsTheCallersMirror(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	caller := filepath.Join(dir, "caller.tfrc")
	if err := os.WriteFile(caller, []byte(`provider_installation {
  filesystem_mirror {
    path    = "/somewhere/tofu-mirror"
    include = ["registry.opentofu.org/hashicorp/*"]
  }
  direct {
    exclude = ["registry.opentofu.org/hashicorp/*"]
  }
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := cliConfig("/tmp/tackler-mirror", caller)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"filesystem_mirror {\n    path    = \"/tmp/tackler-mirror\"\n    include = [\"tunnel49.local/*/*\"]\n  }",
		"filesystem_mirror {\n    path    = \"/somewhere/tofu-mirror\"\n    include = [\"registry.opentofu.org/hashicorp/*\"]\n  }",
		"direct {\n    exclude = [\"tunnel49.local/*/*\", \"registry.opentofu.org/hashicorp/*\"]\n  }",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the harness's CLI configuration lacks\n%s\ngot:\n%s", want, got)
		}
	}

	direct, err := cliConfig("/tmp/tackler-mirror", "")
	if err != nil {
		t.Fatal(err)
	}
	if direct != providerbuild.CLIConfig("/tmp/tackler-mirror") {
		t.Errorf("without a caller's configuration, the harness's is not Plan's:\n%s", direct)
	}
}

// A caller's mirror may serve more than one source, so its include list names two: both must
// come from the caller's mirror and neither go direct.
func TestHarnessConfigurationKeepsEveryProviderOfTheCallersMirror(t *testing.T) {
	t.Parallel()
	caller := filepath.Join(t.TempDir(), "caller.tfrc")
	if err := os.WriteFile(caller, []byte(`provider_installation {
  filesystem_mirror {
    path    = "/somewhere/tofu-mirror"
    include = ["registry.opentofu.org/hashicorp/*", "registry.opentofu.org/example/*"]
  }
  direct {
    exclude = ["registry.opentofu.org/hashicorp/*", "registry.opentofu.org/example/*"]
  }
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := cliConfig("/tmp/tackler-mirror", caller)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"filesystem_mirror {\n    path    = \"/somewhere/tofu-mirror\"\n    include = [\"registry.opentofu.org/hashicorp/*\", \"registry.opentofu.org/example/*\"]\n  }",
		"direct {\n    exclude = [\"tunnel49.local/*/*\", \"registry.opentofu.org/hashicorp/*\", \"registry.opentofu.org/example/*\"]\n  }",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the harness's CLI configuration lacks\n%s\ngot:\n%s", want, got)
		}
	}
}
