// Unit tests of the description reader and its text checks (spec state-maintenance, change
// import-declared-state, design.md Decision 1).
package importdesc_test

import (
	"errors"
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
	root := tree(t, map[string]string{"tofu/2-project-factory/imports/2026-12-14-audit-folder.json": auditFolder})
	descs, problems, err := importdesc.Read(root, "tofu/2-project-factory")
	if err != nil || len(problems) != 0 {
		t.Fatalf("Read: %v %v", problems, err)
	}
	if len(descs) != 1 {
		t.Fatalf("Read found %d descriptions, want 1", len(descs))
	}
	d := descs[0]
	if d.Path != "tofu/2-project-factory/imports/2026-12-14-audit-folder.json" || d.To != "google_folder.audit" || d.ID != "folders/456" ||
		d.Provider != `provider["registry.opentofu.org/hashicorp/google"]` || d.SchemaVersion != 0 {
		t.Errorf("Read gives %+v", d)
	}
	if len(d.Attributes) != 3 || string(d.Attributes["display_name"]) != `"described-value-x"` {
		t.Errorf("Read gives the attributes %v", d.Attributes)
	}
}

// A stage without an imports/ directory has no description.
func TestReadWithoutAnImportsDirectory(t *testing.T) {
	root := tree(t, map[string]string{"tofu/2-project-factory/main.tf": ""})
	descs, problems, err := importdesc.Read(root, "tofu/2-project-factory")
	if err != nil || len(problems) != 0 || len(descs) != 0 {
		t.Errorf("Read gives %v %v %v, want nothing", descs, problems, err)
	}
}

// Scenario: A description in the wrong place or with the wrong name is refused
func TestCheckPathRefusesTheWrongPlaceOrName(t *testing.T) {
	for _, p := range []string{
		"tofu/2-workloads/modules/labels/imports/2026-12-14-audit-folder.json",
		"tofu/2-project-factory/imports/audit-folder.json",
		"tofu/2-project-factory/imports/2026-02-30-audit-folder.json",
		"tofu/2-project-factory/imports/2026-12-14-audit-folder.yaml",
		"tofu/2-project-factory/imports/2026-12-14-Audit_folder.json",
		"tofu/2-project-factory/imports/2026-12-14-.json",
		"tofu/2-project-factory/imports/sub/2026-12-14-audit-folder.json",
		"tofu/imports/2026-12-14-audit-folder.json",
	} {
		err := importdesc.CheckPath(p)
		if err == nil || !strings.Contains(err.Error(), p) {
			t.Errorf("CheckPath(%s) = %v, want a refusal that names the file", p, err)
		}
	}
	if err := importdesc.CheckPath("tofu/2-project-factory/imports/2026-12-14-audit-folder-2.json"); err != nil {
		t.Errorf("CheckPath refuses a description in its place: %v", err)
	}
}

// Read names a file in the stage's imports/ directory with the wrong name.
func TestReadRefusesAFileWithTheWrongName(t *testing.T) {
	root := tree(t, map[string]string{"tofu/2-project-factory/imports/audit-folder.json": auditFolder})
	descs, problems, err := importdesc.Read(root, "tofu/2-project-factory")
	if err != nil || len(descs) != 0 || len(problems) != 1 || !strings.Contains(problems[0].Error(), "tofu/2-project-factory/imports/audit-folder.json") {
		t.Errorf("Read gives %v %v %v, want one problem naming the file", descs, problems, err)
	}
}

// Scenario: A description not in the form is refused (and spec stage-import's "A description
// not in the form")
func TestReadRefusesADescriptionNotInTheForm(t *testing.T) {
	const p = "tofu/2-project-factory/imports/2026-12-14-audit-folder.json"
	for name, content := range map[string]string{
		"not JSON":                  "described-value-x\n",
		"JSON cut short":            `{"to": "described-value-x`,
		"not an object":             `["described-value-x"]`,
		"no provider":               strings.Replace(auditFolder, `"provider": "provider[\"registry.opentofu.org/hashicorp/google\"]",`, "", 1),
		"no attributes":             `{"to": "google_folder.audit", "id": "folders/456", "provider": "provider[\"registry.opentofu.org/hashicorp/google\"]", "schema_version": 0}`,
		"an extra key":              strings.Replace(auditFolder, `"schema_version": 0,`, `"schema_version": 0, "notes": "described-value-x",`, 1),
		"a key twice":               strings.Replace(auditFolder, `"schema_version": 0,`, `"schema_version": 0, "to": "google_folder.other",`, 1),
		"more after the object":     auditFolder + `{"described-value-x": 1}`,
		"to a data source":          strings.Replace(auditFolder, `"to": "google_folder.audit"`, `"to": "data.google_folder.audit"`, 1),
		"to with a splat":           strings.Replace(auditFolder, `"to": "google_folder.audit"`, `"to": "google_folder.audit[*]"`, 1),
		"to a module":               strings.Replace(auditFolder, `"to": "google_folder.audit"`, `"to": "module.audit"`, 1),
		"to not a string":           strings.Replace(auditFolder, `"to": "google_folder.audit"`, `"to": 1`, 1),
		"id empty":                  strings.Replace(auditFolder, `"id": "folders/456"`, `"id": ""`, 1),
		"id not a string":           strings.Replace(auditFolder, `"id": "folders/456"`, `"id": 456`, 1),
		"provider not an address":   strings.Replace(auditFolder, `"provider[\"registry.opentofu.org/hashicorp/google\"]"`, `"hashicorp/google"`, 1),
		"schema_version negative":   strings.Replace(auditFolder, `"schema_version": 0`, `"schema_version": -1`, 1),
		"schema_version a fraction": strings.Replace(auditFolder, `"schema_version": 0`, `"schema_version": 0.5`, 1),
		"schema_version a string":   strings.Replace(auditFolder, `"schema_version": 0`, `"schema_version": "0"`, 1),
		"attributes not an object":  strings.Replace(auditFolder, `{"display_name": "described-value-x", "parent": "organizations/1", "deletion_protection": true}`, `["described-value-x"]`, 1),
		"attributes null":           strings.Replace(auditFolder, `{"display_name": "described-value-x", "parent": "organizations/1", "deletion_protection": true}`, `null`, 1),
		// A line break or other control character would let an ID or address break out of the
		// run pages' Markdown, which list them.
		"id with a line break": strings.Replace(auditFolder, `"id": "folders/456"`, `"id": "folders/456\n\n## described-value-x"`, 1),
		"id with a tab":        strings.Replace(auditFolder, `"id": "folders/456"`, `"id": "folders/\t456"`, 1),
		"to with a line break": strings.Replace(auditFolder, `"to": "google_folder.audit"`, `"to": "google_folder.audit[\"a\nb\"]"`, 1),
		// The seal's lists are separated by white space: plan-id open would refuse the record.
		"to with white space": strings.Replace(auditFolder, `"to": "google_folder.audit"`, `"to": "google_folder.audit[\"good first issue\"]"`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if content == auditFolder {
				t.Fatal("the case doesn't change the description")
			}
			root := tree(t, map[string]string{p: content})
			descs, problems, err := importdesc.Read(root, "tofu/2-project-factory")
			if err != nil || len(descs) != 0 || len(problems) != 1 {
				t.Fatalf("Read gives %v %v %v, want one problem", descs, problems, err)
			}
			msg := problems[0].Error()
			if !strings.Contains(msg, "can't read the description") || !strings.Contains(msg, p) {
				t.Errorf("the problem %q doesn't say it can't read the description %s", msg, p)
			}
			if name == "to with white space" && !strings.Contains(msg, "an address with white space can't be imported this way") {
				t.Errorf("the problem %q doesn't say an address with white space can't be imported this way", msg)
			}
			if strings.Contains(msg, "described-value-x") {
				t.Errorf("the problem shows a value: %q", msg)
			}
		})
	}
}

// Scenario: A description in the wrong place or with the wrong name is refused: a link is
// not a description (it could name a file outside the checkout, or a device that never ends),
// nor is an imports/ directory that is a link; Read and ReadAll refuse both, naming the file.
func TestReadRefusesALink(t *testing.T) {
	outside := tree(t, map[string]string{"elsewhere/2026-12-14-audit-folder.json": auditFolder})
	link := func(t *testing.T, root, name, target string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, p); err != nil {
			t.Fatal(err)
		}
	}
	for name, setUp := range map[string]func(t *testing.T, root string) string{
		"a description that is a link": func(t *testing.T, root string) string {
			const p = "tofu/2-project-factory/imports/2026-12-14-audit-folder.json"
			link(t, root, p, filepath.Join(outside, "elsewhere", "2026-12-14-audit-folder.json"))
			return p
		},
		"a description that is a link to a device": func(t *testing.T, root string) string {
			const p = "tofu/2-project-factory/imports/2026-12-14-audit-folder.json"
			link(t, root, p, os.DevNull)
			return p
		},
		"an imports directory that is a link": func(t *testing.T, root string) string {
			const p = "tofu/2-project-factory/imports"
			link(t, root, p, filepath.Join(outside, "elsewhere"))
			return p
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := tree(t, map[string]string{"tofu/2-project-factory/main.tf": ""})
			p := setUp(t, root)
			descs, problems, err := importdesc.Read(root, "tofu/2-project-factory")
			if err != nil || len(descs) != 0 || len(problems) != 1 || !strings.Contains(problems[0].Error(), p) {
				t.Errorf("Read gives %v %v %v, want one problem naming %s", descs, problems, err, p)
			}
			descs, problems, err = importdesc.ReadAll(root)
			if err != nil || len(descs) != 0 || len(problems) != 1 || !strings.Contains(problems[0].Error(), p) {
				t.Errorf("ReadAll gives %v %v %v, want one problem naming %s", descs, problems, err, p)
			}
		})
	}
}

// An aliased provider's address is in the form.
func TestReadAcceptsAnAliasedProvider(t *testing.T) {
	root := tree(t, map[string]string{"tofu/2-project-factory/imports/2026-12-14-audit-folder.json": strings.Replace(auditFolder,
		`"provider[\"registry.opentofu.org/hashicorp/google\"]"`, `"provider[\"registry.opentofu.org/hashicorp/google\"].beta"`, 1)})
	if _, problems, err := importdesc.Read(root, "tofu/2-project-factory"); err != nil || len(problems) != 0 {
		t.Errorf("Read refuses an aliased provider: %v %v", problems, err)
	}
}

// described is a description of google_folder.audit read from tofu/2-project-factory.
func described(t *testing.T) importdesc.Description {
	t.Helper()
	root := tree(t, map[string]string{"tofu/2-project-factory/imports/2026-12-14-audit-folder.json": auditFolder})
	descs, problems, err := importdesc.Read(root, "tofu/2-project-factory")
	if err != nil || len(problems) != 0 || len(descs) != 1 {
		t.Fatalf("Read: %v %v %v", descs, problems, err)
	}
	return descs[0]
}

// auditBlock is the import block for google_folder.audit on line 3 of stage 1's maintenance.tf.
var auditBlock = importdesc.Block{File: "tofu/2-project-factory/maintenance.tf", Line: 3, To: "google_folder.audit", ID: `"folders/456"`}

// A block and its description are paired.
func TestPairPairsABlockWithItsDescription(t *testing.T) {
	d := described(t)
	pairs, problems := importdesc.Pair([]importdesc.Block{auditBlock}, []importdesc.Description{d})
	if len(problems) != 0 {
		t.Fatalf("Pair: %v", problems)
	}
	if len(pairs) != 1 || pairs[0].Block != auditBlock || pairs[0].Description.Path != d.Path {
		t.Errorf("Pair gives %+v", pairs)
	}
}

// Scenario: An import block without a description
func TestPairNamesABlockWithoutADescription(t *testing.T) {
	pairs, problems := importdesc.Pair([]importdesc.Block{auditBlock}, nil)
	if len(pairs) != 0 || len(problems) != 1 {
		t.Fatalf("Pair gives %v %v, want one problem", pairs, problems)
	}
	var p *importdesc.Problem
	if !errors.As(problems[0], &p) || p.Kind != importdesc.NoDescription || p.To != "google_folder.audit" {
		t.Errorf("the problem is %#v, want NoDescription for google_folder.audit", problems[0])
	}
	for _, want := range []string{"tofu/2-project-factory/maintenance.tf:3", "google_folder.audit", "no description", "tofu/2-project-factory/imports/"} {
		if !strings.Contains(problems[0].Error(), want) {
			t.Errorf("the problem %q doesn't hold %q", problems[0], want)
		}
	}
}

// wantProblem fails the test unless problems is one *Problem of kind holding every text of want.
func wantProblem(t *testing.T, problems []error, kind importdesc.Kind, want ...string) {
	t.Helper()
	if len(problems) != 1 {
		t.Fatalf("Pair gives %d problems, want one: %v", len(problems), problems)
	}
	var p *importdesc.Problem
	if !errors.As(problems[0], &p) || p.Kind != kind {
		t.Errorf("the problem is %#v, want kind %d", problems[0], kind)
	}
	for _, w := range want {
		if !strings.Contains(problems[0].Error(), w) {
			t.Errorf("the problem %q doesn't hold %q", problems[0], w)
		}
	}
}

// Scenario: A description without an import block
func TestPairNamesADescriptionWithoutAnImportBlock(t *testing.T) {
	d := described(t)
	_, problems := importdesc.Pair(nil, []importdesc.Description{d})
	wantProblem(t, problems, importdesc.NoBlock, d.Path, "google_folder.audit", "no import block")
}

// Scenario: A description with another ID (and spec stage-import's "A description that
// doesn't match its block": no ID's value in the message)
func TestPairNamesADescriptionWithAnotherID(t *testing.T) {
	d := described(t)
	for name, id := range map[string]string{
		"another literal":    `"folders/789"`,
		"var.audit_id":       "var.audit_id",
		"a template":         `"folders/${var.audit_id}"`,
		"a literal and more": `"folders/456" # and more`,
		"a quote not closed": `"folders/456`,
	} {
		t.Run(name, func(t *testing.T) {
			b := auditBlock
			b.ID = id
			pairs, problems := importdesc.Pair([]importdesc.Block{b}, []importdesc.Description{d})
			if len(pairs) != 0 {
				t.Errorf("Pair pairs them: %+v", pairs)
			}
			wantProblem(t, problems, importdesc.OtherID, d.Path, "tofu/2-project-factory/maintenance.tf:3", "google_folder.audit", "id")
			if msg := problems[0].Error(); strings.Contains(msg, "folders/") {
				t.Errorf("the problem shows an ID: %q", msg)
			}
		})
	}
}

// A literal id with escapes is the string it writes.
func TestPairReadsALiteralIDWithEscapes(t *testing.T) {
	d := described(t)
	d.ID = `folders/"456"`
	b := auditBlock
	b.ID = `"folders/\"456\""`
	if pairs, problems := importdesc.Pair([]importdesc.Block{b}, []importdesc.Description{d}); len(problems) != 0 || len(pairs) != 1 {
		t.Errorf("Pair gives %v %v, want one pair", pairs, problems)
	}
}

// Scenario: Two descriptions of one object
func TestPairNamesTwoDescriptionsOfOneObject(t *testing.T) {
	d := described(t)
	second := d
	second.Path = "tofu/2-project-factory/imports/2026-12-15-audit.json"
	pairs, problems := importdesc.Pair([]importdesc.Block{auditBlock}, []importdesc.Description{d, second})
	if len(pairs) != 0 {
		t.Errorf("Pair pairs them: %+v", pairs)
	}
	wantProblem(t, problems, importdesc.TwoDescriptions, d.Path, second.Path, "google_folder.audit")
}

// Requirement: Import blocks and descriptions come in pairs (each description has exactly one
// import block)
func TestPairNamesTwoBlocksForOneDescription(t *testing.T) {
	d := described(t)
	second := auditBlock
	second.Line = 9
	pairs, problems := importdesc.Pair([]importdesc.Block{auditBlock, second}, []importdesc.Description{d})
	if len(pairs) != 0 {
		t.Errorf("Pair pairs them: %+v", pairs)
	}
	wantProblem(t, problems, importdesc.TwoBlocks, d.Path, "tofu/2-project-factory/maintenance.tf:3", "tofu/2-project-factory/maintenance.tf:9", "google_folder.audit")
}
