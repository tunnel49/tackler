package githubprovider_test

// Behaviour tests: the provider built as the workflows build it and run by real OpenTofu,
// against a fake GitHub API in this process. They cover the paths Tackler uses: a saved plan
// made with a read token and applied with a write token (ephemeral variable), plans against the
// state only, refresh-only drift checks, setting drift back, adopting with an import block,
// a label deleted outside, refused permissions and destroy. Skipped with -short, and without
// tofu on PATH outside CI.

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"

	"github.com/google/go-github/v76/github"
)

// githubFake is a stateful label API that records which token each write used.
type githubFake struct {
	mu        sync.Mutex
	labels    map[string]*github.Label
	writes    []string // "METHOD name token"
	forbidden bool
}

func newGitHubFake(t *testing.T) (*githubFake, string) {
	g := &githubFake{labels: map[string]*github.Label{}}
	mux := http.NewServeMux()
	base := "/api/v3/repos/tunnel49/{repo}/labels"
	// Labels are kept as <repo>/<name>; writes are recorded as <name>, or <repo>/<name> outside loom.
	key := func(r *http.Request, name string) string { return r.PathValue("repo") + "/" + name }
	shown := func(r *http.Request, name string) string {
		if r.PathValue("repo") == "loom" {
			return name
		}
		return r.PathValue("repo") + "/" + name
	}
	token := func(r *http.Request) string { return strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ") }
	guard := func(h http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			g.mu.Lock()
			defer g.mu.Unlock()
			if g.forbidden {
				http.Error(w, `{"message":"Resource not accessible by integration"}`, http.StatusForbidden)
				return
			}
			h(w, r)
		}
	}
	mux.HandleFunc("GET "+base+"/{name}", guard(func(w http.ResponseWriter, r *http.Request) {
		l, ok := g.labels[key(r, r.PathValue("name"))]
		if !ok {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(l)
	}))
	mux.HandleFunc("POST "+base, guard(func(w http.ResponseWriter, r *http.Request) {
		var l github.Label
		_ = json.NewDecoder(r.Body).Decode(&l)
		g.labels[key(r, l.GetName())] = &l
		g.writes = append(g.writes, "POST "+shown(r, l.GetName())+" "+token(r))
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(l)
	}))
	mux.HandleFunc("PATCH "+base+"/{name}", guard(func(w http.ResponseWriter, r *http.Request) {
		l, ok := g.labels[key(r, r.PathValue("name"))]
		if !ok {
			http.Error(w, `{"message":"Not Found"}`, http.StatusNotFound)
			return
		}
		var in struct {
			NewName     *string `json:"new_name"`
			Color       *string `json:"color"`
			Description *string `json:"description"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		l.Color, l.Description = in.Color, in.Description
		g.writes = append(g.writes, "PATCH "+shown(r, l.GetName())+" "+token(r))
		if in.NewName != nil && *in.NewName != l.GetName() {
			delete(g.labels, key(r, l.GetName()))
			l.Name = in.NewName
			g.labels[key(r, *in.NewName)] = l
		}
		_ = json.NewEncoder(w).Encode(l)
	}))
	mux.HandleFunc("DELETE "+base+"/{name}", guard(func(w http.ResponseWriter, r *http.Request) {
		delete(g.labels, key(r, r.PathValue("name")))
		g.writes = append(g.writes, "DELETE "+shown(r, r.PathValue("name"))+" "+token(r))
		w.WriteHeader(http.StatusNoContent)
	}))
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return g, srv.URL
}

// repoName is "<repo>/<name>" for a name given as either that or a plain name in loom.
func repoName(name string) (string, string) {
	if repo, n, ok := strings.Cut(name, "/"); ok {
		return repo + "/" + n, n
	}
	return "loom/" + name, name
}

func (g *githubFake) set(label, color string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	k, name := repoName(label)
	if color == "" {
		delete(g.labels, k)
		return
	}
	g.labels[k] = &github.Label{Name: github.Ptr(name), Color: github.Ptr(color), Description: github.Ptr("")}
}

func (g *githubFake) color(label string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	k, _ := repoName(label)
	return g.labels[k].GetColor()
}

func (g *githubFake) takeWrites() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	w := g.writes
	g.writes = nil
	return w
}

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
		mirror, buildErr = os.MkdirTemp("", "tackler-mirror")
		if buildErr != nil {
			return
		}
		bin := filepath.Join(mirror, "tunnel49.local", "tackler", "github", "0.0.1", runtime.GOOS+"_"+runtime.GOARCH, "terraform-provider-github_v0.0.1")
		out, err := exec.Command("go", "build", "-o", bin, "../../cmd/terraform-provider-github").CombinedOutput()
		if err != nil {
			buildErr = fmt.Errorf("go build: %v\n%s", err, out)
		}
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
	g, url := newGitHubFake(t)
	r := newRoot(t, url, label)

	// Plan with the read token, apply the saved plan with the write token (apply.yaml).
	r.must(2, "plan", plan, "-refresh=false", "-detailed-exitcode", "-out=plan.tfplan", "-var=token=read-token")
	r.must(0, "apply", plan, "-var=token=write-token", "plan.tfplan")
	if w := g.takeWrites(); len(w) != 1 || w[0] != "POST loom:queued write-token" {
		t.Fatalf("writes: %v (the saved plan must be applied with the apply token)", w)
	}
	if g.color("loom:queued") != "0e8a16" {
		t.Fatal("label not created")
	}

	// Nothing to do: both a state-only plan and a full one agree.
	r.must(0, "plan", plan, "-refresh=false", "-detailed-exitcode", "-var=token=read-token")
	r.must(0, "plan", plan, "-detailed-exitcode", "-var=token=read-token")

	// Someone recolours it in GitHub. The state-only plan doesn't see it; the drift check does.
	g.set("loom:queued", "ff0000")
	r.must(0, "plan", plan, "-refresh=false", "-detailed-exitcode", "-var=token=read-token")
	out := r.must(2, "plan", plan, "-refresh-only", "-detailed-exitcode", "-var=token=read-token")
	if !strings.Contains(out, `"0e8a16" -> "ff0000"`) {
		t.Errorf("drift report doesn't show the change:\n%s", out)
	}
	if g.takeWrites() != nil {
		t.Fatal("a plan wrote to GitHub")
	}

	// drift=revert: plan against the live object sets it back, writing only the difference.
	r.must(2, "plan", plan, "-detailed-exitcode", "-out=plan.tfplan", "-var=token=read-token")
	r.must(0, "apply", plan, "-var=token=write-token", "plan.tfplan")
	if w := g.takeWrites(); len(w) != 1 || w[0] != "PATCH loom:queued write-token" || g.color("loom:queued") != "0e8a16" {
		t.Fatalf("revert: writes %v, colour %s", w, g.color("loom:queued"))
	}

	// drift=accept: a refresh-only plan applied records the live colour and writes nothing.
	g.set("loom:queued", "123456")
	r.must(2, "plan", plan, "-refresh-only", "-detailed-exitcode", "-out=plan.tfplan", "-var=token=read-token")
	r.must(0, "apply", plan, "-var=token=none", "plan.tfplan")
	if w := g.takeWrites(); w != nil {
		t.Fatalf("accept wrote: %v", w)
	}
	if out := r.must(0, "state", "show", "github_label.queued"); !strings.Contains(out, `"123456"`) {
		t.Errorf("state after accept:\n%s", out)
	}
	// The code still says 0e8a16, so the next state-only plan changes it back.
	r.must(2, "plan", plan, "-refresh=false", "-detailed-exitcode", "-var=token=read-token")

	// Deleted outside Tackler: a full plan creates it again.
	g.set("loom:queued", "")
	if out := r.must(2, "plan", plan, "-detailed-exitcode", "-var=token=read-token"); !strings.Contains(out, "will be created") {
		t.Errorf("deleted label not planned for creation:\n%s", out)
	}

	// Removed from the code: destroyed.
	g.set("loom:queued", "0e8a16")
	r.setConfig("")
	r.must(0, "apply", plan, "-auto-approve", "-var=token=write-token")
	if w := g.takeWrites(); len(w) != 1 || w[0] != "DELETE loom:queued write-token" {
		t.Fatalf("destroy: %v", w)
	}
}

// A new name renames the label in place: issues keep it. A delete and create would strip it
// from every issue.
func TestLabelRenamedInPlace(t *testing.T) {
	g, url := newGitHubFake(t)
	r := newRoot(t, url, label)
	r.must(0, "apply", plan, "-auto-approve", "-var=token=write-token")
	g.takeWrites()

	r.setConfig(strings.Replace(label, `name        = "loom:queued"`, `name        = "loom:ready"`, 1))
	out := r.must(2, "plan", plan, "-detailed-exitcode", "-out=plan.tfplan", "-var=token=read-token")
	if !strings.Contains(out, "updated in-place") || strings.Contains(out, "must be replaced") {
		t.Errorf("rename not planned in place:\n%s", out)
	}
	r.must(0, "apply", plan, "-var=token=write-token", "plan.tfplan")
	if w := g.takeWrites(); len(w) != 1 || w[0] != "PATCH loom:queued write-token" {
		t.Fatalf("writes: %v, want one PATCH and no DELETE", w)
	}
	if g.color("loom:ready") != "0e8a16" || g.color("loom:queued") != "" {
		t.Fatal("label not renamed in the API")
	}
	if out := r.must(0, "state", "show", "github_label.queued"); !strings.Contains(out, `"loom/loom:ready"`) {
		t.Errorf("id after rename:\n%s", out)
	}
	r.must(0, "plan", plan, "-detailed-exitcode", "-var=token=read-token")
}

// GitHub can't move a label between repositories, so a new repository replaces it: a create
// in the new repo and a delete in the old one.
func TestLabelMovedToAnotherRepoIsReplaced(t *testing.T) {
	g, url := newGitHubFake(t)
	r := newRoot(t, url, label)
	r.must(0, "apply", plan, "-auto-approve", "-var=token=write-token")
	g.takeWrites()

	r.setConfig(strings.Replace(label, `repository  = "loom"`, `repository  = "temple"`, 1))
	out := r.must(2, "plan", plan, "-detailed-exitcode", "-out=plan.tfplan", "-var=token=read-token")
	if !strings.Contains(out, "must be replaced") || !strings.Contains(out, "# forces replacement") {
		t.Errorf("move not planned as a replace:\n%s", out)
	}
	r.must(0, "apply", plan, "-var=token=write-token", "plan.tfplan")
	w := strings.Join(g.takeWrites(), "|")
	if w != "DELETE loom:queued write-token|POST temple/loom:queued write-token" {
		t.Fatalf("writes: %s", w)
	}
	if g.color("temple/loom:queued") != "0e8a16" || g.color("loom:queued") != "" {
		t.Fatal("label not moved in the API")
	}
	r.must(0, "plan", plan, "-detailed-exitcode", "-var=token=read-token")
}

func TestImportBlockAdoptsExistingLabel(t *testing.T) {
	g, url := newGitHubFake(t)
	g.set("loom:queued", "0e8a16")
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
	if w := g.takeWrites(); len(w) != 1 || w[0] != "PATCH loom:queued write-token" {
		t.Fatalf("writes: %v (import must not create)", w)
	}
	r.must(0, "plan", plan, "-detailed-exitcode", "-var=token=read-token")
}

func TestRefusalsAreExplained(t *testing.T) {
	g, url := newGitHubFake(t)
	r := newRoot(t, url, label)
	r.must(0, "apply", plan, "-auto-approve", "-var=token=write-token")

	g.mu.Lock()
	g.forbidden = true
	g.mu.Unlock()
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
