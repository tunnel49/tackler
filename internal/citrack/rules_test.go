// Unit tests of the maintenance rules (spec state-maintenance, change maintenance-blocks):
// citrack.Check run on a tree's tofu/, one test per scenario of the rules' requirements.
package citrack_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/citrack"
)

// check writes files (slash path under the tree -> content) into a fresh tree and runs the
// rules on its tofu/.
func check(t *testing.T, files map[string]string) []string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	problems, err := citrack.Check(root)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	return problems
}

// passes fails the test when the check found a problem.
func passes(t *testing.T, scenario string, files map[string]string) {
	t.Helper()
	if problems := check(t, files); len(problems) != 0 {
		t.Errorf("Scenario %q: the check fails:\n%s", scenario, strings.Join(problems, "\n"))
	}
}

// Scenario: Maintenance blocks, comments and blank lines are accepted
func TestMaintenanceBlocksCommentsAndBlankLinesAreAccepted(t *testing.T) {
	passes(t, "Maintenance blocks, comments and blank lines are accepted", map[string]string{
		"tofu/2-workloads/maintenance.tf": `# Renames of labels and projects.
// Another comment style.

/* A block comment
   over two lines. */

# 2026-12-14: label tackler:smoke renamed to tackler:proof
moved {
  from = module.labels.github_label.this["tackler/tackler:smoke"]
  to   = module.labels.github_label.this["tackler/tackler:proof"]
}
`,
	})
}
