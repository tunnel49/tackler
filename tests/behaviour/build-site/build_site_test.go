package behaviour_test

// Behaviour test: the built command, run in a copy of the repository's layout, writes the page and
// -check fails once a manifest changes without the page.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
)

func run(t *testing.T, bin, dir string, args ...string) (int, string) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode(), string(out)
	}
	if err != nil {
		t.Fatal(err)
	}
	return 0, string(out)
}

func TestPageFollowsTheManifests(t *testing.T) {
	bin := clitest.Build(t, "./cmd/build-site")
	dir := t.TempDir()
	apps := filepath.Join(dir, "config", "github", "apps")
	_ = os.MkdirAll(apps, 0o755)
	_ = os.WriteFile(filepath.Join(apps, "labels.json"), []byte(`{"name": "tunnel49-tackler-labels", "default_permissions": {"issues": "write"}}`), 0o644)

	if code, out := run(t, bin, dir, "-check"); code != 1 || !strings.Contains(out, "doesn't match config/github/apps") {
		t.Fatalf("-check without a page: %d %s", code, out)
	}
	if code, out := run(t, bin, dir); code != 0 {
		t.Fatalf("%d %s", code, out)
	}
	page, _ := os.ReadFile(filepath.Join(dir, "site", "apps", "index.html"))
	if !strings.Contains(string(page), `"issues":"write"`) {
		t.Errorf("manifest not in the page")
	}
	if code, out := run(t, bin, dir, "-check"); code != 0 {
		t.Fatalf("-check after build: %d %s", code, out)
	}

	_ = os.WriteFile(filepath.Join(apps, "labels.json"), []byte(`{"name": "tunnel49-tackler-labels", "default_permissions": {"issues": "read"}}`), 0o644)
	if code, out := run(t, bin, dir, "-check"); code != 1 || !strings.Contains(out, "::error title=build-site::") {
		t.Fatalf("-check after a manifest change: %d %s", code, out)
	}
}

// The page in the repository is the one the manifests make.
func TestCommittedPageIsCurrent(t *testing.T) {
	bin := clitest.Build(t, "./cmd/build-site")
	repo, _ := filepath.Abs("../../..")
	if code, out := run(t, bin, repo, "-check"); code != 0 {
		t.Fatalf("%d %s", code, out)
	}
}
