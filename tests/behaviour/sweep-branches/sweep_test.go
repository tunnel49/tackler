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
