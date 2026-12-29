// The github-provider tests' harness (openspec/changes/archive/2026-12-12-github-provider-labels/design.md,
// Decision 2): it serves the provider in the test process (internal/testsupport/reattach) and
// runs real OpenTofu on a label configuration in a temporary directory, attached to that
// provider through TF_REATTACH_PROVIDERS, with a CLI configuration that installs nothing for
// tunnel49.local/tackler/github, and every proxy variable pointing at a closed port, so no
// registry can be reached. Only the installation scenario (install_test.go) installs a build of
// the provider, from a local directory, since installing it is what that scenario is about. Nothing here calls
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
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/githubprovider"
	"github.com/tunnel49/tackler/internal/providerbuild"
	"github.com/tunnel49/tackler/internal/testsupport/cachekey"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/reattach"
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

// workDir is a temporary directory holding the configuration as main.tf, with Tackler's
// provider served in the test process for its tofu commands (TF_REATTACH_PROVIDERS) and a CLI
// configuration that installs nothing for that provider.
type workDir struct {
	t   *testing.T
	dir string
	env []string
}

func newWorkDir(t *testing.T, configuration string) *workDir {
	t.Helper()
	needTofu(t)
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte(configuration), 0o644); err != nil {
		t.Fatal(err)
	}
	rc := filepath.Join(t.TempDir(), "tofu.tfrc")
	cli := fmt.Sprintf(`provider_installation {
  direct {
    exclude = [%q]
  }
}
`, source)
	if err := os.WriteFile(rc, []byte(cli), 0o644); err != nil {
		t.Fatal(err)
	}
	w := &workDir{t: t, dir: dir}
	// The provider reads its settings from the environment tofu is given, as the provider
	// process tofu starts would.
	served := reattach.Serve(t, source, githubprovider.Reading(w.getenv))
	w.env = append(tofuEnv(rc), reattach.Env+"="+served)
	return w
}

// getenv is a variable of the directory's tofu environment (the last one wins, as in a
// process's).
func (w *workDir) getenv(name string) string {
	v := ""
	for _, kv := range w.env {
		if k, val, ok := strings.Cut(kv, "="); ok && k == name {
			v = val
		}
	}
	return v
}

// tofuEnv is tofu's environment: this process's, without credentials, proxies or settings that
// would change what tofu does, plus the CLI configuration and closed proxies.
func tofuEnv(rc string) []string {
	var env []string
	// Every variable handed on is part of Go's test cache key (internal/testsupport/cachekey).
	for _, kv := range cachekey.Environ() {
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

// writes are the requests that don't only read: neither GET nor a GraphQL query.
func writes(requests []githubapi.Request) []githubapi.Request {
	var out []githubapi.Request
	for _, r := range requests {
		if !r.IsRead() {
			out = append(out, r)
		}
	}
	return out
}

// issueLabelsPath is an issue's whole set of labels, which a write names all at once.
var issueLabelsPath = regexp.MustCompile(`^/repos/[^/]+/[^/]+/issues/[0-9]+/labels/?$`)

// rulesetPath is one repository ruleset, by its ID: GitHub's one call that changes a ruleset is
// a PUT here, holding the ruleset whole (spec object-writes).
var rulesetPath = regexp.MustCompile(`^/repos/[^/]+/[^/]+/rulesets/[0-9]+$`)

// topicsPath is one repository's topics: GitHub's one call that changes them is a PUT here, holding
// them all (spec object-writes).
var topicsPath = regexp.MustCompile(`^/repos/[^/]+/[^/]+/topics$`)

// environmentPath is one environment of a repository, by its name: GitHub's one call that changes
// one is a PUT here, holding its reviewers as a list (spec object-writes).
var environmentPath = regexp.MustCompile(`^/repos/[^/]+/[^/]+/environments/[^/]+$`)

// viewsPath is where a POST makes one view of a project, naming its one group-by field in a list.
var viewsPath = regexp.MustCompile(`^/orgs/[^/]+/projectsV2/[0-9]+/views$`)

// rulesetsPath is where a POST makes one ruleset of a repository, its rules in a list.
var rulesetsPath = regexp.MustCompile(`^/repos/[^/]+/[^/]+/rulesets$`)

// issueFieldsPath is where a POST makes one issue field, and issueFieldPath where a PATCH changes
// one: each may hold the field's options as a list, since GitHub has no call for one option (spec
// object-writes).
var (
	issueFieldsPath = regexp.MustCompile(`^/orgs/[^/]+/issue-fields$`)
	issueFieldPath  = regexp.MustCompile(`^/orgs/[^/]+/issue-fields/[0-9]+$`)
)

// wholeObjectWrites are the requests that replace a whole object: every PUT, and every write
// that names more than one label, as one to an issue's whole set of labels or one whose JSON
// body holds a list. A PUT of one ruleset by its ID, of one repository's topics or of one environment by its name is GitHub's
// only update of any, and isn't one; nor is a POST that makes one project view or one ruleset,
// which replaces nothing.
func wholeObjectWrites(requests []githubapi.Request) []githubapi.Request {
	var out []githubapi.Request
	for _, r := range writes(requests) {
		if r.Method == http.MethodPut && (rulesetPath.MatchString(r.Path) || topicsPath.MatchString(r.Path) || environmentPath.MatchString(r.Path)) || r.Method == http.MethodPost && (viewsPath.MatchString(r.Path) || rulesetsPath.MatchString(r.Path)) {
			continue
		}
		if (r.Method == http.MethodPost && issueFieldsPath.MatchString(r.Path) || r.Method == http.MethodPatch && issueFieldPath.MatchString(r.Path)) && holdsOnlyOptionsList(r.Body) {
			continue
		}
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

// holdsOnlyOptionsList reports whether body is a JSON object whose only list is its `options`.
func holdsOnlyOptionsList(body string) bool {
	var v map[string]any
	if json.Unmarshal([]byte(body), &v) != nil {
		return false
	}
	for name, field := range v {
		if _, ok := field.([]any); ok && name != "options" {
			return false
		}
	}
	return true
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
		// Importing is set when the change imports the object, with the import's id.
		Importing *struct {
			ID string `json:"id"`
		} `json:"importing"`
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

// stateValues are the attribute values the state records for address, from `tofu show
// -json`; nil when the state doesn't hold it.
func (w *workDir) stateValues(address string) map[string]any {
	w.t.Helper()
	out := w.must("show", "-json")
	var doc struct {
		Values struct {
			RootModule struct {
				Resources []struct {
					Address string         `json:"address"`
					Values  map[string]any `json:"values"`
				} `json:"resources"`
			} `json:"root_module"`
		} `json:"values"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		w.t.Fatalf("tofu show -json is not a state document: %v\n%s", err, out)
	}
	for _, r := range doc.Values.RootModule.Resources {
		if r.Address == address {
			return r.Values
		}
	}
	return nil
}
