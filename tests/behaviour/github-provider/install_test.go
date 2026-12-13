package githubprovider_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/providerbuild"
	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/cachekey"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// Scenario: OpenTofu installs the provider from a local directory
// (The one scenario about the provider's installation: it builds the provider with
// providerbuild.Build, as Plan's step does, and gives tofu no attached provider.)
func TestOpenTofuInstallsTheProviderFromALocalDirectory(t *testing.T) {
	w := newWorkDir(t, labelConfiguration)
	root, err := fakecli.ModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	// The build's inputs, read here so they are part of Go's test cache key.
	cachekey.Files(t, filepath.Join(root, "go.mod"), filepath.Join(root, "go.sum"), filepath.Join(root, "cmd"), filepath.Join(root, "internal"), filepath.Join(root, "tofu", "2-workloads", "versions.tf"))
	rc, err := providerbuild.Build(run.Exec{}, root, filepath.Join(t.TempDir(), "provider"), cachekey.Environ())
	if err != nil {
		t.Fatalf("building the provider into a local directory: %v", err)
	}
	w.env = tofuEnv(rc)

	out, code := w.tofu("init", "-input=false")
	if code != 0 {
		t.Fatalf("tofu init exited %d, want 0:\n%s", code, out)
	}
	lock, err := os.ReadFile(filepath.Join(w.dir, ".terraform.lock.hcl"))
	if err != nil || !strings.Contains(string(lock), `provider "`+source+`"`) {
		t.Errorf("the dependency lock doesn't hold %s (%v):\n%s", source, err, lock)
	}
	installed, _ := filepath.Glob(filepath.Join(w.dir, ".terraform", "providers", filepath.FromSlash(source), "*", "*", "terraform-provider-github*"))
	if len(installed) == 0 {
		t.Errorf("%s isn't installed in .terraform/providers/:\n%s", source, out)
	}
}
