// Behaviour tests for `sweep-branches`, one per scenario of the branch-sweep spec
// (openspec/specs/branch-sweep/spec.md). They call the command's API in-process,
// branchsweep.Main with its arguments, environment and standard streams, against the fake
// GitHub API (internal/testsupport/githubapi) named by GITHUB_API_URL.
package sweepbranches_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/branchsweep"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// "A valid run", as the spec's conventions define it.
const (
	repo    = "tunnel49/tackler"
	ghToken = "ghs_example"
	usage   = "usage: sweep-branches"
)

// sweep describes one run: a valid run unless changed.
type sweep struct {
	args  []string
	env   map[string]string
	unset []string
}

// result is what one run of sweep-branches left.
type result struct {
	Code                    int
	Stdout, Stderr, RunPage string
}

// runSweep runs sweep-branches as s describes against api.
func runSweep(t *testing.T, api *githubapi.Server, s sweep) result {
	t.Helper()
	summary := filepath.Join(t.TempDir(), "summary.md")
	env := map[string]string{
		"GITHUB_REPOSITORY":   repo,
		"GITHUB_API_URL":      api.URL(),
		"GITHUB_TOKEN":        ghToken,
		"GITHUB_STEP_SUMMARY": summary,
	}
	for k, v := range s.env {
		env[k] = v
	}
	for _, name := range s.unset {
		delete(env, name)
	}
	var environ []string
	for k, v := range env {
		environ = append(environ, k+"="+v)
	}
	var stdout, stderr bytes.Buffer
	code := branchsweep.Main(s.args, environ, &stdout, &stderr)
	page, _ := os.ReadFile(summary)
	res := result{Code: code, Stdout: stdout.String(), Stderr: stderr.String(), RunPage: string(page)}
	for where, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr} {
		if strings.Contains(text, ghToken) {
			t.Errorf("the token appears in %s:\n%s", where, text)
		}
	}
	return res
}

func noRequest(t *testing.T, api *githubapi.Server) {
	t.Helper()
	for _, r := range api.Requests() {
		t.Errorf("a request was made to GitHub: %s %s", r.Method, r.Path)
	}
}

// --- Requirement: The branches of merged pull requests are deleted with `sweep-branches` ---

// Scenario: Wrong arguments to sweep-branches
func TestWrongArgumentsToSweepBranches(t *testing.T) {
	for _, args := range [][]string{{"main"}, {"--all"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			api := githubapi.New(t)
			res := runSweep(t, api, sweep{args: args})
			if res.Code != 2 {
				t.Errorf("exit code = %d, want 2\nstderr:\n%s", res.Code, res.Stderr)
			}
			found := false
			for _, l := range strings.Split(res.Stderr, "\n") {
				found = found || strings.TrimSpace(l) == usage
			}
			if !found {
				t.Errorf("stderr has no line %q:\n%s", usage, res.Stderr)
			}
			noRequest(t, api)
		})
	}
}

func errorLines(stderr string) []string {
	var out []string
	for _, l := range strings.Split(stderr, "\n") {
		if strings.HasPrefix(l, "::error::") {
			out = append(out, l)
		}
	}
	return out
}

// stopped checks "Stopped" as the spec defines it and returns the ::error:: lines, joined.
func stopped(t *testing.T, res result) string {
	t.Helper()
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1 (stopped)\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) == 0 {
		t.Errorf("no ::error:: line on stderr:\n%s", res.Stderr)
	}
	return strings.Join(lines, "\n")
}

func mentions(t *testing.T, msg string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(msg, p) {
			t.Errorf("%q does not contain %q", msg, p)
		}
	}
}

// --- Requirement: The settings are checked before any call ---

// Scenario: sweep-branches's settings are missing or malformed (no GITHUB_TOKEN,
// GITHUB_REPOSITORY=tackler)
func TestSweepBranchesSettingsAreMissingOrMalformed(t *testing.T) {
	api := githubapi.New(t)
	res := runSweep(t, api, sweep{unset: []string{"GITHUB_TOKEN"}, env: map[string]string{"GITHUB_REPOSITORY": "tackler"}})
	msg := stopped(t, res)
	if n := len(errorLines(res.Stderr)); n != 1 {
		t.Errorf("want one message, got %d", n)
	}
	mentions(t, msg, "GITHUB_TOKEN", "GITHUB_REPOSITORY")
	noRequest(t, api)
}

// Scenario: sweep-branches's settings are missing or malformed (GITHUB_API_URL=example-api)
func TestSweepBranchesAPIAddressIsMalformed(t *testing.T) {
	api := githubapi.New(t)
	res := runSweep(t, api, sweep{env: map[string]string{"GITHUB_API_URL": "example-api"}})
	mentions(t, stopped(t, res), "GITHUB_API_URL")
	noRequest(t, api)
}
