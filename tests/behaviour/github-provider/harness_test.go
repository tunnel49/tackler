// The github-provider tests' harness (openspec/changes/archive/2026-12-12-github-provider-labels/design.md,
// Decision 2): it builds the provider once per test run into an unpacked filesystem mirror and
// runs real OpenTofu on a label configuration in a temporary directory, with a CLI
// configuration that installs tunnel49.local/tackler/github from that mirror only, and every
// proxy variable pointing at a closed port, so no registry can be reached. Nothing here calls
// GitHub: tofu runs without any GitHub, Google or Gandi credential.
package githubprovider_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/providerbuild"
	"github.com/tunnel49/tackler/internal/testsupport/clitest"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// source is the provider's source address.
const source = providerbuild.Source

// tofuTimeout bounds one tofu command.
const tofuTimeout = 5 * time.Minute

// deadProxy is a closed local port: any request tofu tries to send over the network fails.
const deadProxy = "http://127.0.0.1:9"

// labelConfiguration is the spec's "label configuration".
const labelConfiguration = `terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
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

resource "github_label" "smoke" {
  repository  = "tackler"
  name        = "tackler:smoke"
  color       = "0e8a16"
  description = "Proves the path"
}
`

var (
	mirrorOnce sync.Once
	mirrorDir  string
	mirrorErr  error
)

func TestMain(m *testing.M) {
	code := m.Run()
	if mirrorDir != "" {
		os.RemoveAll(mirrorDir)
	}
	os.Exit(code)
}

// needTofu skips the test without tofu on PATH, outside CI only.
func needTofu(t *testing.T) string {
	t.Helper()
	bin, err := exec.LookPath("tofu")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("tofu is not on PATH: ci must install OpenTofu before the tests")
		}
		t.Skip("tofu is not on PATH")
	}
	return bin
}

// mirror builds the provider once per test run and puts it in an unpacked filesystem mirror:
// <mirror>/<hostname>/<namespace>/<type>/<version>/<os>_<arch>/terraform-provider-github.
func mirror(t *testing.T) string {
	t.Helper()
	mirrorOnce.Do(func() {
		bin, err := clitest.Build("./cmd/terraform-provider-github")
		if err != nil {
			mirrorErr = err
			return
		}
		mirrorDir, mirrorErr = os.MkdirTemp("", "tackler-provider-mirror-")
		if mirrorErr != nil {
			return
		}
		// The version stage 2 requires, from its one source.
		root, err := fakecli.ModuleRoot()
		if err != nil {
			mirrorErr = err
			return
		}
		version, err := providerbuild.Version(root)
		if err != nil {
			mirrorErr = err
			return
		}
		dir := filepath.Join(mirrorDir, filepath.FromSlash(source), version, runtime.GOOS+"_"+runtime.GOARCH)
		if mirrorErr = os.MkdirAll(dir, 0o755); mirrorErr != nil {
			return
		}
		data, err := os.ReadFile(bin)
		if err != nil {
			mirrorErr = err
			return
		}
		mirrorErr = os.WriteFile(filepath.Join(dir, "terraform-provider-github"), data, 0o755)
	})
	if mirrorErr != nil {
		t.Fatalf("building the provider into a mirror: %v", mirrorErr)
	}
	return mirrorDir
}

// workDir is a temporary directory holding the configuration as main.tf and a CLI
// configuration that installs Tackler's provider from the mirror and nothing else from it.
type workDir struct {
	t   *testing.T
	dir string
	env []string
}

func newWorkDir(t *testing.T, configuration string) *workDir {
	t.Helper()
	needTofu(t)
	m := mirror(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(configuration), 0o644); err != nil {
		t.Fatal(err)
	}
	rc := filepath.Join(t.TempDir(), "tofu.tfrc")
	cli := fmt.Sprintf(`provider_installation {
  filesystem_mirror {
    path    = %q
    include = [%q]
  }
  direct {
    exclude = [%q]
  }
}
`, m, source, source)
	if err := os.WriteFile(rc, []byte(cli), 0o644); err != nil {
		t.Fatal(err)
	}
	return &workDir{t: t, dir: dir, env: tofuEnv(rc)}
}

// tofuEnv is tofu's environment: this process's, without credentials, proxies or settings that
// would change what tofu does, plus the CLI configuration and closed proxies.
func tofuEnv(rc string) []string {
	var env []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		if droppedVar(name) {
			continue
		}
		env = append(env, kv)
	}
	return append(env,
		"TF_CLI_CONFIG_FILE="+rc,
		"TF_IN_AUTOMATION=1",
		"TF_INPUT=0",
		"CHECKPOINT_DISABLE=1",
		"HTTPS_PROXY="+deadProxy, "https_proxy="+deadProxy,
		"HTTP_PROXY="+deadProxy, "http_proxy="+deadProxy,
		"ALL_PROXY="+deadProxy, "all_proxy="+deadProxy,
	)
}

// droppedVar reports whether tofu must not see the variable.
func droppedVar(name string) bool {
	switch strings.ToLower(name) {
	case "https_proxy", "http_proxy", "all_proxy", "no_proxy":
		return true
	}
	for _, p := range []string{"GOOGLE_", "CLOUDSDK_", "TF_", "GANDI_", "GITHUB_", "GH_"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

// newAPI is the spec's fake GitHub API: tunnel49/tackler exists and holds the labels bug and
// loom:working, and its issue 1 carries bug. When the test ends, it fails the test if the fake
// got a write that replaces a whole object (spec scenario "No write replaces a whole object",
// which covers every scenario of the spec).
func newAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := githubapi.New(t)
	t.Cleanup(func() {
		for _, r := range wholeObjectWrites(api.Requests()) {
			t.Errorf("the fake GitHub API got %s %s %s, a write that replaces a whole object: want no PUT and no write naming more than one label", r.Method, r.Path, strings.TrimSpace(r.Body))
		}
	})
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "bug", Color: "d73a4a"})
	api.SetLabel("tunnel49/tackler", githubapi.Label{Name: "loom:working", Color: "fbca04"})
	api.LabelIssue("tunnel49/tackler", 1, "bug")
	return api
}

// at points the provider at api through GITHUB_API_URL (design.md, Decision 3).
func (w *workDir) at(api *githubapi.Server) *workDir {
	w.env = append(w.env, "GITHUB_API_URL="+api.URL())
	return w
}

// writes are the requests that aren't GET.
func writes(requests []githubapi.Request) []githubapi.Request {
	var out []githubapi.Request
	for _, r := range requests {
		if r.Method != http.MethodGet {
			out = append(out, r)
		}
	}
	return out
}

// issueLabelsPath is an issue's whole set of labels, which a write names all at once.
var issueLabelsPath = regexp.MustCompile(`^/repos/[^/]+/[^/]+/issues/[0-9]+/labels/?$`)

// wholeObjectWrites are the requests that replace a whole object: every PUT, and every write
// that names more than one label, as one to an issue's whole set of labels or one whose JSON
// body holds a list.
func wholeObjectWrites(requests []githubapi.Request) []githubapi.Request {
	var out []githubapi.Request
	for _, r := range writes(requests) {
		if r.Method == http.MethodPut || issueLabelsPath.MatchString(r.Path) || holdsList(r.Body) {
			out = append(out, r)
		}
	}
	return out
}

// holdsList reports whether body is a JSON list, or a JSON object with a list among its values.
func holdsList(body string) bool {
	var v any
	if json.Unmarshal([]byte(body), &v) != nil {
		return false
	}
	switch v := v.(type) {
	case []any:
		return true
	case map[string]any:
		for _, field := range v {
			if _, ok := field.([]any); ok {
				return true
			}
		}
	}
	return false
}

// must runs tofu and fails the test unless it exits 0.
func (w *workDir) must(args ...string) string {
	w.t.Helper()
	out, code := w.tofu(args...)
	if code != 0 {
		w.t.Fatalf("tofu %s exited %d, want 0:\n%s", strings.Join(args, " "), code, out)
	}
	return out
}

// tofu runs tofu in the directory and returns its combined output and exit code.
func (w *workDir) tofu(args ...string) (string, int) {
	w.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), tofuTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "tofu", append(args, "-no-color")...)
	cmd.Dir = w.dir
	cmd.Env = w.env
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return out.String(), 0
	case errors.As(err, &exit):
		return out.String(), exit.ExitCode()
	default:
		w.t.Fatalf("running tofu %s: %v", strings.Join(args, " "), err)
		return "", -1
	}
}

// write replaces the directory's configuration.
func (w *workDir) write(configuration string) {
	w.t.Helper()
	if err := os.WriteFile(filepath.Join(w.dir, "main.tf"), []byte(configuration), 0o644); err != nil {
		w.t.Fatal(err)
	}
}

// planChange is one resource change of `tofu show -json <plan>`.
type planChange struct {
	Address string `json:"address"`
	Change  struct {
		Actions      []string       `json:"actions"`
		Before       map[string]any `json:"before"`
		After        map[string]any `json:"after"`
		AfterUnknown map[string]any `json:"after_unknown"`
		// ReplacePaths are the attributes that force a replacement, each as a path.
		ReplacePaths [][]any `json:"replace_paths"`
	} `json:"change"`
}

// changes are the resource changes of the saved plan file in the directory.
func (w *workDir) changes(plan string) []planChange {
	w.t.Helper()
	out := w.must("show", "-json", plan)
	var doc struct {
		ResourceChanges []planChange `json:"resource_changes"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		w.t.Fatalf("tofu show -json %s is not a plan document: %v\n%s", plan, err, out)
	}
	return doc.ResourceChanges
}

// proposed are the changes of the saved plan file that do something, leaving out no-ops.
func (w *workDir) proposed(plan string) []planChange {
	w.t.Helper()
	var proposed []planChange
	for _, c := range w.changes(plan) {
		if !slices.Equal(c.Change.Actions, []string{"no-op"}) {
			proposed = append(proposed, c)
		}
	}
	return proposed
}
