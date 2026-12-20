// Unit tests of the run page's log copy (design.md Decisions 1 and 2 of summaries-in-the-log).
package runpage_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/runpage"
)

func TestTextOfHeadingsCodeBlocksSpansAndLinks(t *testing.T) {
	md := "## Stage 2-project-factory\n\nChanges: yes\n\n````text\nPlan: 1 to add.\n```inner```\n````\n\n" +
		"- `google_folder.units`\n- `` a`b ``\n\nTo apply it, [start Setup · Apply](https://example/apply.yaml) now.\n"
	want := "Stage 2-project-factory\n\nChanges: yes\n\n  Plan: 1 to add.\n  ```inner```\n\n" +
		"- google_folder.units\n- a`b\n\nTo apply it, start Setup · Apply (https://example/apply.yaml) now.\n"
	if got := runpage.Text(md); got != want {
		t.Errorf("Text =\n%q\nwant\n%q", got, want)
	}
}

func TestALinkInACodeSpanStaysAsItIs(t *testing.T) {
	if got, want := runpage.Text("`[a](b)` and an unclosed ` tick\n"), "[a](b) and an unclosed ` tick\n"; got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}
}

func TestAppendWritesTheLogFirstThenThePage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "summary")
	if err := os.WriteFile(path, []byte("before\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var log bytes.Buffer
	if err := runpage.Append(path, &log, "## Done\n"); err != nil {
		t.Fatal(err)
	}
	page, _ := os.ReadFile(path)
	if string(page) != "before\n## Done\n" {
		t.Errorf("page = %q", page)
	}
	if !strings.Contains(log.String(), "Done\n") {
		t.Errorf("log = %q", log.String())
	}
}

func TestTheLogHoldsTheSectionWhenThePageCantBeWritten(t *testing.T) {
	var log bytes.Buffer
	err := runpage.Append(filepath.Join(t.TempDir(), "missing", "summary"), &log, "## Done\n")
	if err == nil || !errors.Is(err, os.ErrNotExist) {
		t.Errorf("err = %v, want a missing directory", err)
	}
	if !strings.Contains(log.String(), "Done\n") {
		t.Errorf("log = %q", log.String())
	}
}

func TestATableRowIsOneLineNamingItsColumns(t *testing.T) {
	md := "Before\n| Object | Approved plan | New plan | Attributes that differ |\n|---|---|---|---|\n" +
		"| `a[\"x\\|y\"]` | none | update | `labels`, `name` |\n| output `o` | update | none | |\nAfter\n"
	want := "Before\nObject: a[\"x|y\"]; Approved plan: none; New plan: update; Attributes that differ: labels, name\n" +
		"Object: output o; Approved plan: update; New plan: none\nAfter\n"
	if got := runpage.Text(md); got != want {
		t.Errorf("Text =\n%q\nwant\n%q", got, want)
	}
}
