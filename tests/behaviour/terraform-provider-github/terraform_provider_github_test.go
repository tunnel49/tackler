package behaviour_test

// Behaviour tests: the provider binary, built as the workflows build it, and run by real OpenTofu,
// against a fake GitHub API in this process. They cover the paths Tackler uses: a saved plan
// made with a read token and applied with a write token (ephemeral variable), plans against the
// state only, refresh-only drift checks, setting drift back, adopting with an import block,
// a label deleted outside, refused permissions and destroy. Skipped with -short, and without
// tofu on PATH outside CI.

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// tofuRoot is a working directory with the provider installed from a mirror, as in the workflows.
type tofuRoot struct {
	t   *testing.T
	dir string
	env []string
}

var (
	buildOnce sync.Once
	mirror    string
	buildErr  error
)

func newRoot(t *testing.T, apiURL, config string) *tofuRoot {
	t.Helper()
	if testing.Short() {
		t.Skip("builds the provider and runs tofu")
	}
	if _, err := exec.LookPath("tofu"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("no tofu on PATH: ci must install OpenTofu before the tests")
		}
		t.Skip("no tofu on PATH")
	}
	buildOnce.Do(func() {
		bin := clitest.Build(t, "./cmd/terraform-provider-github")
		mirror, buildErr = os.MkdirTemp("", "tackler-mirror")
		if buildErr != nil {
			return
		}
		dst := filepath.Join(mirror, "tunnel49.local", "tackler", "github", "0.0.1", runtime.GOOS+"_"+runtime.GOARCH, "terraform-provider-github_v0.0.1")
		if buildErr = os.MkdirAll(filepath.Dir(dst), 0o755); buildErr != nil {
			return
		}
		b, err := os.ReadFile(bin)
		if err != nil {
			buildErr = err
			return
		}
		buildErr = os.WriteFile(dst, b, 0o755)
	})
	if buildErr != nil {
		t.Fatal(buildErr)
	}
	dir := t.TempDir()
	rc := filepath.Join(dir, ".tofurc")
	_ = os.WriteFile(rc, []byte(fmt.Sprintf("provider_installation {\n  filesystem_mirror {\n    path = %q\n  }\n}\n", mirror)), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "main.tf"), []byte(`terraform {
  required_providers {
    github = { source = "tunnel49.local/tackler/github" }
  }
}

variable "token" {
  type      = string
  ephemeral = true
}

provider "github" {
  owner = "tunnel49"
  token = var.token
}
`+config), 0o644)
	r := &tofuRoot{t: t, dir: dir, env: append(os.Environ(), "TF_CLI_CONFIG_FILE="+rc, "TACKLER_API_URL="+apiURL+"/", "TF_IN_AUTOMATION=1")}
	r.must(0, "init", "-input=false")
	return r
}

// run runs tofu and returns its exit code and output.
func (r *tofuRoot) run(args ...string) (int, string) {
	r.t.Helper()
	cmd := exec.Command("tofu", append(args, "-no-color")...)
	cmd.Dir, cmd.Env = r.dir, r.env
	out, err := cmd.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode(), string(out)
	}
	if err != nil {
		r.t.Fatal(err)
	}
	return 0, string(out)
}

func (r *tofuRoot) must(code int, args ...string) string {
	r.t.Helper()
	got, out := r.run(args...)
	if got != code {
		r.t.Fatalf("tofu %s: exit %d, want %d\n%s", strings.Join(args, " "), got, code, out)
	}
	return out
}

func (r *tofuRoot) setConfig(config string) {
	b, _ := os.ReadFile(filepath.Join(r.dir, "main.tf"))
	head, _, _ := strings.Cut(string(b), "# resources\n")
	_ = os.WriteFile(filepath.Join(r.dir, "main.tf"), []byte(head+"# resources\n"+config), 0o644)
}

const label = `# resources
resource "github_label" "queued" {
  repository  = "loom"
  name        = "loom:queued"
  color       = "0e8a16"
  description = "Ready for the implement agent"
}
`

const plan = "-input=false"

func TestLabelLifecycle(t *testing.T) {
	g, url := githubapi.New(t)
	r := newRoot(t, url, label)

	// Plan with the read token, apply the saved plan with the write token (apply.yaml).
	r.must(2, "plan", plan, "-refresh=false", "-detailed-exitcode", "-out=plan.tfplan", "-var=token=read-token")
	r.must(0, "apply", plan, "-var=token=write-token", "plan.tfplan")
	if w := g.TakeWrites(); len(w) != 1 || w[0] != "POST loom:queued write-token" {
		t.Fatalf("writes: %v (the saved plan must be applied with the apply token)", w)
	}
	if g.Color("loom:queued") != "0e8a16" {
		t.Fatal("label not created")
	}

	// Nothing to do: both a state-only plan and a full one agree.
	r.must(0, "plan", plan, "-refresh=false", "-detailed-exitcode", "-var=token=read-token")
	r.must(0, "plan", plan, "-detailed-exitcode", "-var=token=read-token")

	// Someone recolours it in GitHub. The state-only plan doesn't see it; the drift check does.
	g.Set("loom:queued", "ff0000")
	r.must(0, "plan", plan, "-refresh=false", "-detailed-exitcode", "-var=token=read-token")
	out := r.must(2, "plan", plan, "-refresh-only", "-detailed-exitcode", "-var=token=read-token")
	if !strings.Contains(out, `"0e8a16" -> "ff0000"`) {
		t.Errorf("drift report doesn't show the change:\n%s", out)
	}
	if g.TakeWrites() != nil {
		t.Fatal("a plan wrote to GitHub")
	}

	// Plan with "undo them" (refresh): plan against the live object sets it back, writing only the difference.
	r.must(2, "plan", plan, "-detailed-exitcode", "-out=plan.tfplan", "-var=token=read-token")
	r.must(0, "apply", plan, "-var=token=write-token", "plan.tfplan")
	if w := g.TakeWrites(); len(w) != 1 || w[0] != "PATCH loom:queued write-token" || g.Color("loom:queued") != "0e8a16" {
		t.Fatalf("revert: writes %v, colour %s", w, g.Color("loom:queued"))
	}

	// Plan with "keep them" (refresh-only): a refresh-only plan applied records the live colour and writes nothing.
	g.Set("loom:queued", "123456")
	r.must(2, "plan", plan, "-refresh-only", "-detailed-exitcode", "-out=plan.tfplan", "-var=token=read-token")
	r.must(0, "apply", plan, "-var=token=none", "plan.tfplan")
	if w := g.TakeWrites(); w != nil {
		t.Fatalf("accept wrote: %v", w)
	}
	if out := r.must(0, "state", "show", "github_label.queued"); !strings.Contains(out, `"123456"`) {
		t.Errorf("state after accept:\n%s", out)
	}
	// The code still says 0e8a16, so the next state-only plan changes it back.
	r.must(2, "plan", plan, "-refresh=false", "-detailed-exitcode", "-var=token=read-token")

	// Deleted outside Tackler: a full plan creates it again.
	g.Set("loom:queued", "")
	if out := r.must(2, "plan", plan, "-detailed-exitcode", "-var=token=read-token"); !strings.Contains(out, "will be created") {
		t.Errorf("deleted label not planned for creation:\n%s", out)
	}

	// Removed from the code: destroyed.
	g.Set("loom:queued", "0e8a16")
	r.setConfig("")
	r.must(0, "apply", plan, "-auto-approve", "-var=token=write-token")
	if w := g.TakeWrites(); len(w) != 1 || w[0] != "DELETE loom:queued write-token" {
		t.Fatalf("destroy: %v", w)
	}
}

// A new name renames the label in place: issues keep it. A delete and create would strip it
// from every issue.
func TestLabelRenamedInPlace(t *testing.T) {
	g, url := githubapi.New(t)
	r := newRoot(t, url, label)
	r.must(0, "apply", plan, "-auto-approve", "-var=token=write-token")
	g.TakeWrites()

	r.setConfig(strings.Replace(label, `name        = "loom:queued"`, `name        = "loom:ready"`, 1))
	out := r.must(2, "plan", plan, "-detailed-exitcode", "-out=plan.tfplan", "-var=token=read-token")
	if !strings.Contains(out, "updated in-place") || strings.Contains(out, "must be replaced") {
		t.Errorf("rename not planned in place:\n%s", out)
	}
	r.must(0, "apply", plan, "-var=token=write-token", "plan.tfplan")
	if w := g.TakeWrites(); len(w) != 1 || w[0] != "PATCH loom:queued write-token" {
		t.Fatalf("writes: %v, want one PATCH and no DELETE", w)
	}
	if p := g.TakePatches(); len(p) != 1 || p[0] != "new_name" {
		t.Errorf("PATCH sent %v, want only the new name", p)
	}
	if g.Color("loom:ready") != "0e8a16" || g.Color("loom:queued") != "" {
		t.Fatal("label not renamed in the API")
	}
	if out := r.must(0, "state", "show", "github_label.queued"); !strings.Contains(out, `"loom/loom:ready"`) {
		t.Errorf("id after rename:\n%s", out)
	}
	r.must(0, "plan", plan, "-detailed-exitcode", "-var=token=read-token")
}

// GitHub can't move a label between repositories, so a new repository replaces it: a create
// in the new repo and a delete in the old one.
// Labels in config/github/labels.yaml are keyed by "<repo>/<name>", as the labels module keys
// them, so a rename changes the key. With a moved block from the old key it is still one PATCH.
const keyed = `# resources
locals {
  labels = { "loom/NAME" = { repo = "loom", name = "NAME" } }
}
resource "github_label" "this" {
  for_each    = local.labels
  repository  = each.value.repo
  name        = each.value.name
  color       = "0e8a16"
  description = "Ready for the implement agent"
}
`

func TestLabelRenamedInConfigWithMovedBlock(t *testing.T) {
	g, url := githubapi.New(t)
	r := newRoot(t, url, strings.ReplaceAll(keyed, "NAME", "loom:queued"))
	r.must(0, "apply", plan, "-auto-approve", "-var=token=write-token")
	g.TakeWrites()

	renamed := strings.ReplaceAll(keyed, "NAME", "loom:ready")
	r.setConfig(renamed)
	if out := r.must(2, "plan", plan, "-detailed-exitcode", "-var=token=read-token"); !strings.Contains(out, "will be destroyed") {
		t.Errorf("without a moved block a new key is a new label; plan:\n%s", out)
	}

	r.setConfig(renamed + `
moved {
  from = github_label.this["loom/loom:queued"]
  to   = github_label.this["loom/loom:ready"]
}
`)
	out := r.must(2, "plan", plan, "-detailed-exitcode", "-out=plan.tfplan", "-var=token=read-token")
	if !strings.Contains(out, "updated in-place") || !strings.Contains(out, "0 to destroy") {
		t.Errorf("rename with a moved block not planned in place:\n%s", out)
	}
	r.must(0, "apply", plan, "-var=token=write-token", "plan.tfplan")
	if w := g.TakeWrites(); len(w) != 1 || w[0] != "PATCH loom:queued write-token" {
		t.Fatalf("writes: %v, want one PATCH and no DELETE", w)
	}
}

// A 404 also comes from a repository the App can't see. Then the drift check must fail, not
// report the labels as deleted (which "keep them" would drop from the state).
func TestHiddenRepositoryIsNotTakenAsDeletedLabels(t *testing.T) {
	g, url := githubapi.New(t)
	r := newRoot(t, url, label)
	r.must(0, "apply", plan, "-auto-approve", "-var=token=write-token")

	g.Hide("loom")
	code, out := r.run("plan", plan, "-refresh-only", "-detailed-exitcode", "-var=token=read-token")
	if code != 1 || !strings.Contains(out, "Repository not visible") {
		t.Fatalf("exit %d, want the refresh to fail:\n%s", code, out)
	}
	if out := r.must(0, "state", "list"); !strings.Contains(out, "github_label.queued") {
		t.Errorf("label left the state:\n%s", out)
	}
}

func TestLabelMovedToAnotherRepoIsReplaced(t *testing.T) {
	g, url := githubapi.New(t)
	r := newRoot(t, url, label)
	r.must(0, "apply", plan, "-auto-approve", "-var=token=write-token")
	g.TakeWrites()

	r.setConfig(strings.Replace(label, `repository  = "loom"`, `repository  = "temple"`, 1))
	out := r.must(2, "plan", plan, "-detailed-exitcode", "-out=plan.tfplan", "-var=token=read-token")
	if !strings.Contains(out, "must be replaced") || !strings.Contains(out, "# forces replacement") {
		t.Errorf("move not planned as a replace:\n%s", out)
	}
	r.must(0, "apply", plan, "-var=token=write-token", "plan.tfplan")
	w := strings.Join(g.TakeWrites(), "|")
	if w != "DELETE loom:queued write-token|POST temple/loom:queued write-token" {
		t.Fatalf("writes: %s", w)
	}
	if g.Color("temple/loom:queued") != "0e8a16" || g.Color("loom:queued") != "" {
		t.Fatal("label not moved in the API")
	}
	r.must(0, "plan", plan, "-detailed-exitcode", "-var=token=read-token")
}

func TestImportBlockAdoptsExistingLabel(t *testing.T) {
	g, url := githubapi.New(t)
	g.Set("loom:queued", "0e8a16")
	r := newRoot(t, url, label+`
import {
  to = github_label.queued
  id = "loom/loom:queued"
}
`)
	// The description differs (live "" vs code), so the import comes with an update.
	out := r.must(2, "plan", plan, "-detailed-exitcode", "-out=plan.tfplan", "-var=token=read-token")
	if !strings.Contains(out, `(imported from "loom/loom:queued")`) || !strings.Contains(out, "1 to import, 0 to add, 1 to change") {
		t.Errorf("import plan:\n%s", out)
	}
	r.must(0, "apply", plan, "-var=token=write-token", "plan.tfplan")
	if w := g.TakeWrites(); len(w) != 1 || w[0] != "PATCH loom:queued write-token" {
		t.Fatalf("writes: %v (import must not create)", w)
	}
	r.must(0, "plan", plan, "-detailed-exitcode", "-var=token=read-token")
}

func TestRefusalsAreExplained(t *testing.T) {
	g, url := githubapi.New(t)
	r := newRoot(t, url, label)
	r.must(0, "apply", plan, "-auto-approve", "-var=token=write-token")

	g.Forbid()
	_, out := r.run("plan", plan, "-var=token=read-token")
	if !strings.Contains(out, "Permission refused") {
		t.Errorf("403 not explained:\n%s", out)
	}

	// An empty token (a token step that didn't run) stops before any call.
	_, out = r.run("plan", plan, "-var=token=")
	if !strings.Contains(out, "No token") {
		t.Errorf("empty token:\n%s", out)
	}
}
