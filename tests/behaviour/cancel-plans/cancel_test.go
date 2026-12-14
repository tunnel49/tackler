// Behaviour tests for `cancel-plans`, one per scenario of the cancel-plans spec
// (openspec/changes/apply-cancels-plan/specs/cancel-plans/spec.md). They call the command's API
// in-process, plancancel.Main with its arguments, environment and standard streams, against the
// fake GitHub API (internal/testsupport/githubapi) named by GITHUB_API_URL.
package cancelplans_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/plancancel"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// "A valid run", as the spec's conventions define it.
const (
	repo    = "tunnel49/tackler"
	ghToken = "ghs_example"
	usage   = "usage: cancel-plans"
)

// cancel describes one run: a valid run unless changed.
type cancel struct {
	args  []string
	env   map[string]string
	unset []string
}

// result is what one run of cancel-plans left.
type result struct {
	Code           int
	Stdout, Stderr string
}

// runCancel runs cancel-plans as c describes against api.
func runCancel(t *testing.T, api *githubapi.Server, c cancel) result {
	t.Helper()
	env := map[string]string{
		"GITHUB_REPOSITORY": repo,
		"GITHUB_API_URL":    api.URL(),
		"GITHUB_TOKEN":      ghToken,
	}
	for k, v := range c.env {
		env[k] = v
	}
	for _, name := range c.unset {
		delete(env, name)
	}
	var environ []string
	for k, v := range env {
		environ = append(environ, k+"="+v)
	}
	var stdout, stderr bytes.Buffer
	code := plancancel.Main(c.args, environ, &stdout, &stderr)
	return result{Code: code, Stdout: stdout.String(), Stderr: stderr.String()}
}

func noRequest(t *testing.T, api *githubapi.Server) {
	t.Helper()
	for _, r := range api.Requests() {
		t.Errorf("a request was made to GitHub: %s %s", r.Method, r.Path)
	}
}

// --- Requirement: Cancel the Plan runs that haven't finished with `cancel-plans` ---

// Scenario: Wrong arguments to cancel-plans
func TestWrongArgumentsToCancelPlans(t *testing.T) {
	for _, args := range [][]string{{"12"}, {"--all"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			api := githubapi.New(t)
			res := runCancel(t, api, cancel{args: args})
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
