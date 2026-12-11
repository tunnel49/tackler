package planid_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
)

const sha = "aaaabbbbccccddddeeeeffff0000111122223333"

// planned lays out a plan job's tofu/ directory: a saved plan, a lock file, a provider and a
// checked-out .tf file (not sealed).
func planned(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write := func(rel, content string) {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("0-bootstrap/plan.tfplan", "encrypted plan")
	write("0-bootstrap/.terraform.lock.hcl", "lock")
	write("0-bootstrap/.terraform/providers/x/terraform-provider-x", "binary")
	write("0-bootstrap/main.tf", "code")
	return dir
}

func meta() planid.Meta {
	return planid.Meta{RunID: "123", HeadSHA: sha, Refresh: "state",
		Changes: map[string]bool{"0-bootstrap": true}, Generation: map[string]string{"0-bootstrap": "7"}, Modules: []string{}}
}

func TestSealedPlanOpens(t *testing.T) {
	dir := planned(t)
	id, err := planid.Seal(dir, meta())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(id, "123-") || len(id) != len("123-")+16 {
		t.Fatalf("id %q", id)
	}
	// Code outside the seal may differ (Apply checks out the same commit anyway).
	_ = os.WriteFile(filepath.Join(dir, "0-bootstrap", "main.tf"), []byte("other"), 0o644)
	m, err := planid.Open(dir, " "+strings.ToUpper(id)+"\n", sha)
	if err != nil {
		t.Fatal(err)
	}
	if !m.Changes["0-bootstrap"] || m.Generation["0-bootstrap"] != "7" || m.Refresh != "state" {
		t.Errorf("%+v", m)
	}
}

func TestChangedFilesDontOpen(t *testing.T) {
	for _, rel := range []string{"0-bootstrap/plan.tfplan", "0-bootstrap/.terraform.lock.hcl", "0-bootstrap/.terraform/providers/x/terraform-provider-x", planid.MetaFile, "1-resman/plan.tfplan"} {
		dir := planned(t)
		id, err := planid.Seal(dir, meta())
		if err != nil {
			t.Fatal(err)
		}
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, rel)), 0o755)
		_ = os.WriteFile(filepath.Join(dir, rel), []byte("swapped"), 0o644)
		if _, err := planid.Open(dir, id, sha); err == nil || !strings.Contains(err.Error(), "don't match") {
			t.Errorf("%s changed: %v", rel, err)
		}
	}
}

func TestOpensOnlyAtThePlannedCommit(t *testing.T) {
	dir := planned(t)
	id, _ := planid.Seal(dir, meta())
	if _, err := planid.Open(dir, id, strings.Repeat("9", 40)); err == nil {
		t.Error("opened at another commit")
	}
	other := strings.Replace(id, "123-", "124-", 1)
	if _, err := planid.Open(dir, other, sha); err == nil {
		t.Error("opened under another run's ID")
	}
}

// The upload follows links, so a provider linked into .terraform hashes like its copy.
func TestLinksHashLikeCopies(t *testing.T) {
	linked, copied := planned(t), planned(t)
	target := filepath.Join(t.TempDir(), "x")
	_ = os.MkdirAll(target, 0o755)
	_ = os.WriteFile(filepath.Join(target, "terraform-provider-x"), []byte("binary"), 0o644)
	p := filepath.Join(linked, "0-bootstrap", ".terraform", "providers", "x")
	_ = os.RemoveAll(p)
	if err := os.Symlink(target, p); err != nil {
		t.Fatal(err)
	}
	a, err := planid.Seal(linked, meta())
	if err != nil {
		t.Fatal(err)
	}
	b, _ := planid.Seal(copied, meta())
	if a != b {
		t.Errorf("%s != %s", a, b)
	}
}

func TestParse(t *testing.T) {
	for _, bad := range []string{"", "123", "abc-0123456789abcdef", "123-0123456789abcde", "123-0123456789abcdeg", "123-0123456789abcdef0"} {
		if _, _, err := planid.Parse(bad); err == nil {
			t.Errorf("parsed %q", bad)
		}
	}
	if run, sum, err := planid.Parse("123-0123456789ABCDEF"); err != nil || run != "123" || sum != "0123456789abcdef" {
		t.Errorf("%s %s %v", run, sum, err)
	}
}

func TestCheckRun(t *testing.T) {
	good := planid.Run{ID: 123, Path: planid.Workflow, HeadBranch: "main", HeadSHA: sha, Event: "push", Status: "completed", Conclusion: "success"}
	good.Repository.FullName = "tunnel49/tackler"
	if err := planid.CheckRun(good, "123", "tunnel49/tackler", sha); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(*planid.Run){
		"another workflow": func(r *planid.Run) { r.Path = ".github/workflows/apply.yaml" },
		"another branch":   func(r *planid.Run) { r.HeadBranch = "feature" },
		"a pull request":   func(r *planid.Run) { r.Event = "pull_request" },
		"still running":    func(r *planid.Run) { r.Status, r.Conclusion = "in_progress", "" },
		"failed":           func(r *planid.Run) { r.Conclusion = "failure" },
		"main moved":       func(r *planid.Run) { r.HeadSHA = strings.Repeat("9", 40) },
		"another repo":     func(r *planid.Run) { r.Repository.FullName = "someone/tackler" },
		"another run":      func(r *planid.Run) { r.ID = 124 },
	}
	for name, change := range cases {
		r := good
		change(&r)
		if err := planid.CheckRun(r, "123", "tunnel49/tackler", sha); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
