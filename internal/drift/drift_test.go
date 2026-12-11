package drift_test

import (
	"github.com/tunnel49/tackler/internal/drift"

	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/run"
)

var roots = []string{"0-bootstrap", "1-resman", "2-workloads"}

func TestCollect(t *testing.T) {
	dir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(dir, "tofu", "2-workloads"), 0o755)
	// The runner fails the step on drift, so a drift root's outcome is failure.
	_ = os.WriteFile(filepath.Join(dir, "tofu", "2-workloads", "drift.md"), []byte("## drift.Root 2-workloads: drift\n"), 0o644)
	got := drift.Collect(dir, roots, map[string]string{"0-bootstrap": "success", "1-resman": "failure", "2-workloads": "failure"})
	want := []drift.Root{{"0-bootstrap", drift.Clean, ""}, {"1-resman", drift.Failed, ""}, {"2-workloads", drift.Drift, "## drift.Root 2-workloads: drift\n"}}
	if len(got) != len(want) {
		t.Fatalf("got %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("%d: got %v, want %v", i, got[i], want[i])
		}
	}
	if got := drift.Collect(dir, roots, map[string]string{"0-bootstrap": "success", "1-resman": "skipped"}); len(got) != 1 {
		t.Errorf("skipped roots: %v", got)
	}
}

func TestOpensAnIssue(t *testing.T) {
	f := &run.Fake{Responses: []run.Response{{Prefix: "gh issue create", Result: run.Result{Stdout: "https://github.com/tunnel49/tackler/issues/9\n"}}}}
	res := []drift.Root{{"0-bootstrap", drift.Clean, ""}, {"2-workloads", drift.Drift, "~ label colour\n"}}
	got, err := drift.Sync(context.Background(), f, "tunnel49/tackler", res, "https://run/1")
	if err != nil || got != "opened https://github.com/tunnel49/tackler/issues/9" {
		t.Fatalf("got %q, %v", got, err)
	}
	last := f.Calls[len(f.Calls)-1]
	if !strings.HasPrefix(last.Line(), "gh issue create --title "+drift.Title+" --label tackler:drift --body-file - --repo tunnel49/tackler") {
		t.Errorf("create: %s", last.Line())
	}
	if !strings.Contains(last.Opts.Stdin, "| 2-workloads | drift |") || !strings.Contains(last.Opts.Stdin, "~ label colour") || !strings.Contains(last.Opts.Stdin, "https://run/1") {
		t.Errorf("body: %s", last.Opts.Stdin)
	}
	if !strings.HasPrefix(f.Lines()[1], "gh label create tackler:drift --force") {
		t.Errorf("label not ensured: %v", f.Lines())
	}
}

func TestUpdatesTheOpenIssue(t *testing.T) {
	f := &run.Fake{Responses: []run.Response{{Prefix: "gh issue list", Result: run.Result{Stdout: "7\n"}}}}
	got, err := drift.Sync(context.Background(), f, "o/r", []drift.Root{{"1-resman", drift.Failed, ""}}, "u")
	if err != nil || got != "updated #7" {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, l := range f.Lines() {
		if strings.HasPrefix(l, "gh issue create") {
			t.Errorf("opened a second issue: %v", f.Lines())
		}
	}
	if l := f.Lines()[1]; l != "gh issue edit 7 --body-file - --repo o/r" {
		t.Errorf("edit: %s", l)
	}
}

func TestClosesWhenClean(t *testing.T) {
	f := &run.Fake{Responses: []run.Response{{Prefix: "gh issue list", Result: run.Result{Stdout: "7\n"}}}}
	got, err := drift.Sync(context.Background(), f, "o/r", []drift.Root{{"0-bootstrap", drift.Clean, ""}}, "u")
	if err != nil || got != "closed #7" {
		t.Fatalf("got %q, %v", got, err)
	}
	if l := f.Lines()[1]; l != "gh issue close 7 --comment No drift any more: u --repo o/r" {
		t.Errorf("close: %s", l)
	}
	f = &run.Fake{}
	if got, _ := drift.Sync(context.Background(), f, "o/r", []drift.Root{{"0-bootstrap", drift.Clean, ""}}, "u"); got != "no drift" || len(f.Calls) != 1 {
		t.Errorf("clean with no issue: %q, %v", got, f.Lines())
	}
}

func TestBodyIsCut(t *testing.T) {
	b := drift.Body([]drift.Root{{"2-workloads", drift.Drift, strings.Repeat("x", 100_000)}}, "u")
	if len(b) > 61_000 || !strings.Contains(b, "(cut;") {
		t.Errorf("len %d", len(b))
	}
}
