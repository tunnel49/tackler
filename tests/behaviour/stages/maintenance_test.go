// Behaviour tests of spec state-maintenance (change maintenance-blocks) on the repository's
// stage code: the maintenance rules (internal/citrack, the check ci's maintenance track runs
// too) on tofu/, read as text, with no `tofu init`.
package stages_test

import (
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
