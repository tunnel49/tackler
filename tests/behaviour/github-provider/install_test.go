package githubprovider_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Scenario: OpenTofu installs the provider from a local directory
func TestOpenTofuInstallsTheProviderFromALocalDirectory(t *testing.T) {
	w := newWorkDir(t, labelConfiguration)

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
