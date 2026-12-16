package stage_test

// Unit tests of the import-block finder (design.md Decision 2 of plan-refuses-adoption), which
// the stage-plan scenarios of the requirements "A stage that would adopt an object is not
// planned" and "An adoption Plan can't check is refused" rest on.

import (
	"errors"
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
	wantBlocks(t, got, stage.ImportBlock{File: "adopt.tf", Line: 1, To: "google_folder.units", ID: `"folders/123"`})
}

// Scenario: An import block with for_each or a computed address
func TestFinderRecordsForEach(t *testing.T) {
	got := findImports(t, map[string]string{
		"adopt.tf": "import {\n  for_each = var.folders\n  to       = google_folder.f[each.key]\n  id       = each.value\n}\n",
	})
	wantBlocks(t, got, stage.ImportBlock{File: "adopt.tf", Line: 1, To: "google_folder.f[each.key]", ID: "each.value", ForEach: true})
}

// Scenario: A commented-out import block does not count
func TestFinderSkipsCommentsAndStrings(t *testing.T) {
	got := findImports(t, map[string]string{
		"main.tf": `# import {
#   to = google_folder.a
# }
// import {
//   to = google_folder.b
// }
/*
import {
  to = google_folder.c
}
*/
locals {
  note  = "import { to = google_folder.d }"
  quote = "a \" import {"
  tmpl  = "${ {x = "}"} } import {"
  lit   = "$${ import { %%{"
}
import { # a comment after the brace
  to = google_folder.e // a trailing comment
  id = "folders/1" /* and a block comment */
}
`,
	})
	wantBlocks(t, got, stage.ImportBlock{File: "main.tf", Line: 18, To: "google_folder.e", ID: `"folders/1"`})
}

// Scenario: A commented-out import block does not count
func TestFinderSkipsHeredocsAndNestedBlocks(t *testing.T) {
	got := findImports(t, map[string]string{
		"main.tf": `locals {
  a = <<EOF
}
import {
  to = google_folder.a
EOF
  b = <<-EOT
    }]) import {
      to = google_folder.b
    EOT
}
resource "terraform_data" "x" {
  import {
    to = google_folder.c
  }
}
import {
  to = google_folder.d
}
`,
	})
	wantBlocks(t, got, stage.ImportBlock{File: "main.tf", Line: 17, To: "google_folder.d"})
}

// Scenario: Import blocks in every kind of code file count
func TestFinderReadsTheFilesOpenTofuReads(t *testing.T) {
	block := func(to string) string { return "import {\n  to = " + to + "\n  id = \"x\"\n}\n" }
	got := findImports(t, map[string]string{
		"a.tf":               block("google_folder.a"),
		"b.tofu":             "\n" + block("google_folder.b"),
		"b.tf":               block("google_folder.hidden_by_b_tofu"),
		"c_override.tf":      block("google_folder.c"),
		".hidden.tf":         block("google_folder.dot"),
		"backup.tf~":         block("google_folder.tilde"),
		"#emacs.tf#":         block("google_folder.hash"),
		"notes.txt":          block("google_folder.txt"),
		"tests/x.tftest.hcl": block("google_folder.tests"),
		"modules/m/main.tf":  block("google_folder.module"),
		"z.tf":               "variable \"x\" {}\n" + block("google_folder.z1") + block("google_folder.z2"),
		"dir.tf/placeholder": "",
	})
	wantBlocks(t, got,
		stage.ImportBlock{File: "a.tf", Line: 1, To: "google_folder.a", ID: `"x"`},
		stage.ImportBlock{File: "b.tofu", Line: 2, To: "google_folder.b", ID: `"x"`},
		stage.ImportBlock{File: "c_override.tf", Line: 1, To: "google_folder.c", ID: `"x"`},
		stage.ImportBlock{File: "z.tf", Line: 2, To: "google_folder.z1", ID: `"x"`},
		stage.ImportBlock{File: "z.tf", Line: 6, To: "google_folder.z2", ID: `"x"`},
	)
}

// Scenario: Import blocks in every kind of code file count
func TestFinderReadsJSONCode(t *testing.T) {
	got := findImports(t, map[string]string{
		"a.tf.json":   `{"import": {"to": "google_folder.a", "id": "x"}}`,
		"b.tofu.json": "{\n  \"resource\": {},\n  \"import\": [\n    {\"to\": \"google_folder.b1\"},\n    {\"for_each\": \"${var.x}\", \"to\": \"google_folder.b2[each.key]\"}\n  ]\n}\n",
		"b.tf.json":   `{"import": {"to": "google_folder.hidden_by_b_tofu_json"}}`,
		"c.tf.json":   `{"import": {"to": 5}}`,
		"d.tf.json":   `{"locals": {"import": {"to": "google_folder.nested"}}}`,
	})
	wantBlocks(t, got,
		stage.ImportBlock{File: "a.tf.json", Line: 1, To: "google_folder.a", ID: `"x"`},
		stage.ImportBlock{File: "b.tofu.json", Line: 3, To: "google_folder.b1"},
		stage.ImportBlock{File: "b.tofu.json", Line: 3, To: "google_folder.b2[each.key]", ForEach: true},
		stage.ImportBlock{File: "c.tf.json", Line: 1, To: ""},
	)
}

// Scenario: A code file Plan can't read
func TestFinderNamesAFileItCantRead(t *testing.T) {
	for name, file := range map[string]struct{ name, content string }{
		"unterminated comment":  {"adopt.tf", "/* never closed\nimport {\n"},
		"unterminated string":   {"adopt.tf", "locals {\n  a = \"never closed\n}\n"},
		"unterminated template": {"adopt.tf", "locals {\n  a = \"${ never closed\"\n}\n"},
		"unterminated heredoc":  {"adopt.tf", "locals {\n  a = <<EOF\nnever closed\n}\n"},
		"unclosed brace":        {"adopt.tf", "import {\n  to = google_folder.a\n"},
		"extra brace":           {"adopt.tf", "locals {}\n}\n"},
		"mismatched brackets":   {"adopt.tf", "locals {\n  a = [1, 2}\n]\n"},
		"not JSON":              {"adopt.tf.json", "{\"import\": [ this is not JSON\n"},
		"JSON not an object":    {"adopt.tofu.json", "[]\n"},
		"JSON trailing data":    {"adopt.tf.json", "{} {}\n"},
		"JSON import a string":  {"adopt.tf.json", "{\"import\": \"google_folder.a\"}\n"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := stage.FindImports(codeDir(t, map[string]string{"main.tf": "locals {}\n", file.name: file.content}))
			var cant *stage.CodeError
			if !errors.As(err, &cant) || cant.File != file.name {
				t.Errorf("err = %v, want a CodeError for %s", err, file.name)
			}
		})
	}
}

// Scenario: An import block with for_each or a computed address
func TestLiteralAddresses(t *testing.T) {
	for _, to := range []string{
		"google_folder.units",
		"google_folder.f[0]",
		`google_folder.f["a b"]`,
		`module.repos.github_repository.repo["loom"]`,
		`module.a[1].module.b["x"].t_y.n-z`,
	} {
		if !stage.LiteralAddress(to) {
			t.Errorf("%s is not taken for a literal address", to)
		}
	}
	for _, to := range []string{
		"",
		"google_folder",
		"google_folder.f[each.key]",
		"google_folder.f[local.name]",
		`google_folder.f["${var.x}"]`,
		`google_folder.f["%{if true}x%{endif}"]`,
		`google_folder.f["a\"b"]`,
		"google_folder.f[-1]",
		"google_folder.f.g",
		"data.google_project.p.x",
		"module.m",
		"data.x",
		"module.m.google_folder",
		"google_folder.f[0][1]",
		"1x.y",
	} {
		if stage.LiteralAddress(to) {
			t.Errorf("%q is taken for a literal address", to)
		}
	}
}

// Scenario: Every object to adopt is named
func TestFinderReadsToAsOneExpression(t *testing.T) {
	got := findImports(t, map[string]string{
		"adopt.tf": "import {\n  id = \"loom\"\n  to = module.repos . github_repository.repo[ \"loom\" ]\n}\n" +
			"import {\n  id = \"x\"\n  to = google_folder.f[\n    local.name\n  ]\n}\n",
	})
	wantBlocks(t, got,
		stage.ImportBlock{File: "adopt.tf", Line: 1, To: `module.repos.github_repository.repo["loom"]`, ID: `"loom"`},
		stage.ImportBlock{File: "adopt.tf", Line: 5, To: "google_folder.f[local.name]", ID: `"x"`},
	)
}

// Scenario: An import block with a computed ID (change import-declared-state): the finder
// records id as written, a JSON string as a quoted literal, so a template stays one.
func TestFinderRecordsTheIDExpression(t *testing.T) {
	got := findImports(t, map[string]string{
		"a.tf":      "import {\n  to = google_folder.a\n  id = \"folders/${var.units_id}\"\n}\nimport {\n  to = google_folder.b\n  id = local.units_id\n}\n",
		"b.tf.json": `{"import": [{"to": "google_folder.c", "id": "folders/${var.x}"}, {"to": "google_folder.d", "id": 5}, {"to": "google_folder.e"}]}`,
	})
	wantBlocks(t, got,
		stage.ImportBlock{File: "a.tf", Line: 1, To: "google_folder.a", ID: `"folders/${var.units_id}"`},
		stage.ImportBlock{File: "a.tf", Line: 5, To: "google_folder.b", ID: "local.units_id"},
		stage.ImportBlock{File: "b.tf.json", Line: 1, To: "google_folder.c", ID: `"folders/${var.x}"`},
		stage.ImportBlock{File: "b.tf.json", Line: 1, To: "google_folder.d", ID: "5"},
		stage.ImportBlock{File: "b.tf.json", Line: 1, To: "google_folder.e"},
	)
}
