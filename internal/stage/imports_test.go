package stage_test

// Unit tests of the import-block finder (design.md Decision 2 of plan-refuses-adoption), which
// the stage-plan scenarios of the requirements "A stage that would adopt an object is not
// planned" and "An adoption Plan can't check is refused" rest on.

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

// codeDir writes files (name -> content) to a new directory and returns it.
func codeDir(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func findImports(t *testing.T, files map[string]string) []stage.ImportBlock {
	t.Helper()
	blocks, err := stage.FindImports(codeDir(t, files))
	if err != nil {
		t.Fatalf("FindImports: %v", err)
	}
	return blocks
}

func wantBlocks(t *testing.T, got []stage.ImportBlock, want ...stage.ImportBlock) {
	t.Helper()
	if len(got) == 0 && len(want) == 0 {
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("blocks:\n got %+v\nwant %+v", got, want)
	}
}

// Scenario: The code adopts an object not yet in the state
func TestFinderFindsANativeImportBlock(t *testing.T) {
	got := findImports(t, map[string]string{
		"adopt.tf": "import {\n  to = google_folder.units\n  id = \"folders/123\"\n}\n",
	})
	wantBlocks(t, got, stage.ImportBlock{File: "adopt.tf", Line: 1, To: "google_folder.units"})
}

// Scenario: An import block with for_each or a computed address
func TestFinderRecordsForEach(t *testing.T) {
	got := findImports(t, map[string]string{
		"adopt.tf": "import {\n  for_each = var.folders\n  to       = google_folder.f[each.key]\n  id       = each.value\n}\n",
	})
	wantBlocks(t, got, stage.ImportBlock{File: "adopt.tf", Line: 1, To: "google_folder.f[each.key]", ForEach: true})
}
