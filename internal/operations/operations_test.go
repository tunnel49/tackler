// Unit tests of the maintenance operations' reading (openspec/changes/archive/2026-12-14-sealed-maintenance-operations,
// spec plan-run, requirement "Maintenance operations are read and checked before anything is
// called"; design.md Decision 1).
package operations_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/operations"
)

func lines(ops []operations.Op) []string {
	var out []string
	for _, op := range ops {
		out = append(out, op.String())
	}
	return out
}

// Scenario: Operations one per line or separated by semicolons
func TestOperationsOnePerLineOrSeparatedBySemicolons(t *testing.T) {
	text := "untaint   google_folder.units\n\n  forget google_folder.old; move\tgoogle_folder.a google_folder.b\r\n" +
		"import module.repos.github_repository.repo[\"lo;om\"] tunnel49/loom;\n"
	ops, err := operations.Parse(text)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	want := []string{
		"untaint google_folder.units",
		"forget google_folder.old",
		"move google_folder.a google_folder.b",
		`import module.repos.github_repository.repo["lo;om"] tunnel49/loom`,
	}
	if got := lines(ops); !slices.Equal(got, want) {
		t.Errorf("operations = %q, want %q", got, want)
	}
	if ops[3].Verb != "import" || ops[3].Address != `module.repos.github_repository.repo["lo;om"]` || ops[3].ID != "tunnel49/loom" {
		t.Errorf("import read as %+v", ops[3])
	}
	if ops[2].Address != "google_folder.a" || ops[2].To != "google_folder.b" {
		t.Errorf("move read as %+v", ops[2])
	}
	if none, err := operations.Parse(" \n;\n"); err != nil || len(none) != 0 {
		t.Errorf("Parse of blanks = %v, %v; want none", none, err)
	}
}

// Scenario: A malformed operation
func TestAMalformedOperation(t *testing.T) {
	for _, op := range []string{
		"taint google_folder.units",
		"untaint",
		"untaint google_folder.units extra",
		"import google_folder.units",
		"forget google_folder.f[local.name]",
		"move google_folder.a",
		"untaint -lock=false",
		"import google_folder.units -folders/1",
		`import google_folder.units folders/"1"`,
		`import google_folder.units folders/\1`,
		"import google_folder.units folders/${var.x}",
		"import google_folder.units folders/%{if}",
		"move google_folder.a data.google_folder.b",
		// OpenTofu's removed block takes no instance key.
		`forget google_folder.f["a"]`,
		"forget module.m[0].google_folder.f",
	} {
		t.Run(op, func(t *testing.T) {
			ops, err := operations.Parse("untaint google_folder.ok\n" + op + "\n")
			if err == nil {
				t.Fatalf("Parse(%q) = %q, want an error", op, lines(ops))
			}
			if msg := err.Error(); !strings.Contains(msg, "operation") || !strings.Contains(msg, strconv.Quote(op)) {
				t.Errorf("error = %q, want it to contain \"operation\" and %s", msg, strconv.Quote(op))
			}
		})
	}
}

// Scenario: One address, one operation
func TestOneAddressOneOperation(t *testing.T) {
	for text, address := range map[string]string{
		"forget google_folder.units; import google_folder.units folders/1":       "google_folder.units",
		"untaint google_folder.a; move google_folder.a google_folder.b":          "google_folder.a",
		"move google_folder.x google_folder.b\nimport google_folder.b folders/2": "google_folder.b",
		"untaint google_folder.c\nuntaint google_folder.c":                       "google_folder.c",
	} {
		t.Run(text, func(t *testing.T) {
			ops, err := operations.Parse(text)
			if err == nil {
				t.Fatalf("Parse(%q) = %q, want an error", text, lines(ops))
			}
			if msg := err.Error(); !strings.Contains(msg, address) || !strings.Contains(msg, "more than one operation") {
				t.Errorf("error = %q, want it to contain %s and \"more than one operation\"", msg, address)
			}
		})
	}
}

// The run-only code of the operations (design.md Decisions 3 and 6): import, removed (the object
// kept) and moved blocks; untaint has none.
func TestTheRunOnlyCode(t *testing.T) {
	ops, err := operations.Parse("untaint google_folder.t\nimport module.repos.github_repository.repo[\"loom\"] tunnel49/loom\n" +
		"forget google_folder.old\nmove google_folder.a google_folder.b")
	if err != nil {
		t.Fatal(err)
	}
	want := `import {
  to = module.repos.github_repository.repo["loom"]
  id = "tunnel49/loom"
}

removed {
  from = google_folder.old
  lifecycle {
    destroy = false
  }
}

moved {
  from = google_folder.a
  to   = google_folder.b
}
`
	if got := operations.Code(ops); got != want {
		t.Errorf("Code =\n%s\nwant\n%s", got, want)
	}
	untaint, _ := operations.Parse("untaint google_folder.t")
	if got := operations.Code(untaint); got != "" {
		t.Errorf("Code of an untaint = %q, want none", got)
	}
}
