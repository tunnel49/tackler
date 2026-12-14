// Unit tests of the description reader and its text checks (spec state-maintenance, change
// import-declared-state, design.md Decision 1).
package importdesc_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
)

// tree writes files (slash path under the tree -> content) into a fresh directory.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// auditFolder is a description of google_folder.audit, in the form.
const auditFolder = `{
  "to": "google_folder.audit",
  "id": "folders/456",
  "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",
  "schema_version": 0,
  "attributes": {"display_name": "described-value-x", "parent": "organizations/1", "deletion_protection": true}
}
`

// Scenario: A description in its place is accepted
func TestReadReadsADescriptionInItsPlace(t *testing.T) {
	root := tree(t, map[string]string{"tofu/1-resman/imports/2026-12-14-audit-folder.json": auditFolder})
	descs, problems, err := importdesc.Read(root, "tofu/1-resman")
	if err != nil || len(problems) != 0 {
		t.Fatalf("Read: %v %v", problems, err)
	}
	if len(descs) != 1 {
		t.Fatalf("Read found %d descriptions, want 1", len(descs))
	}
	d := descs[0]
	if d.Path != "tofu/1-resman/imports/2026-12-14-audit-folder.json" || d.To != "google_folder.audit" || d.ID != "folders/456" ||
		d.Provider != `provider["registry.opentofu.org/hashicorp/google"]` || d.SchemaVersion != 0 {
		t.Errorf("Read gives %+v", d)
	}
	if len(d.Attributes) != 3 || string(d.Attributes["display_name"]) != `"described-value-x"` {
		t.Errorf("Read gives the attributes %v", d.Attributes)
	}
}

// A stage without an imports/ directory has no description.
func TestReadWithoutAnImportsDirectory(t *testing.T) {
	root := tree(t, map[string]string{"tofu/1-resman/main.tf": ""})
	descs, problems, err := importdesc.Read(root, "tofu/1-resman")
	if err != nil || len(problems) != 0 || len(descs) != 0 {
		t.Errorf("Read gives %v %v %v, want nothing", descs, problems, err)
	}
}

// Scenario: A description in the wrong place or with the wrong name is refused
func TestCheckPathRefusesTheWrongPlaceOrName(t *testing.T) {
	for _, p := range []string{
		"tofu/2-workloads/modules/labels/imports/2026-12-14-audit-folder.json",
		"tofu/1-resman/imports/audit-folder.json",
		"tofu/1-resman/imports/2026-02-30-audit-folder.json",
		"tofu/1-resman/imports/2026-12-14-audit-folder.yaml",
		"tofu/1-resman/imports/2026-12-14-Audit_folder.json",
		"tofu/1-resman/imports/2026-12-14-.json",
		"tofu/1-resman/imports/sub/2026-12-14-audit-folder.json",
		"tofu/imports/2026-12-14-audit-folder.json",
	} {
		err := importdesc.CheckPath(p)
		if err == nil || !strings.Contains(err.Error(), p) {
			t.Errorf("CheckPath(%s) = %v, want a refusal that names the file", p, err)
		}
	}
	if err := importdesc.CheckPath("tofu/1-resman/imports/2026-12-14-audit-folder-2.json"); err != nil {
		t.Errorf("CheckPath refuses a description in its place: %v", err)
	}
}

// Read names a file in the stage's imports/ directory with the wrong name.
func TestReadRefusesAFileWithTheWrongName(t *testing.T) {
	root := tree(t, map[string]string{"tofu/1-resman/imports/audit-folder.json": auditFolder})
	descs, problems, err := importdesc.Read(root, "tofu/1-resman")
	if err != nil || len(descs) != 0 || len(problems) != 1 || !strings.Contains(problems[0].Error(), "tofu/1-resman/imports/audit-folder.json") {
		t.Errorf("Read gives %v %v %v, want one problem naming the file", descs, problems, err)
	}
}
