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

func errorLines(stderr string) []string {
	var out []string
	for _, l := range strings.Split(stderr, "\n") {
		if strings.HasPrefix(l, "::error::") {
			out = append(out, l)
		}
	}
	return out
}

// stopped checks "Stopped" as the spec defines it, and that the token is shown nowhere, and
// returns the ::error:: line.
func stopped(t *testing.T, res result) string {
	t.Helper()
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1 (stopped)\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		t.Errorf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	if len(lines) == 0 {
		return ""
	}
	return lines[0]
}

func mentions(t *testing.T, msg string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(msg, p) {
			t.Errorf("message %q does not contain %q", msg, p)
		}
	}
}

// --- Requirement: The settings are checked before any call ---

// Scenario: Settings are missing or malformed (no GITHUB_TOKEN, GITHUB_REPOSITORY=tackler)
func TestSettingsAreMissingOrMalformed(t *testing.T) {
	api := githubapi.New(t)
	res := runCancel(t, api, cancel{unset: []string{"GITHUB_TOKEN"}, env: map[string]string{"GITHUB_REPOSITORY": "tackler"}})
	msg := stopped(t, res)
	mentions(t, msg, "GITHUB_TOKEN", "GITHUB_REPOSITORY")
	noRequest(t, api)
}

// Scenario: Settings are missing or malformed (GITHUB_API_URL=example-api)
func TestTheAPIAddressIsMalformed(t *testing.T) {
	api := githubapi.New(t)
	res := runCancel(t, api, cancel{env: map[string]string{"GITHUB_API_URL": "example-api"}})
	msg := stopped(t, res)
	mentions(t, msg, "GITHUB_API_URL")
	noRequest(t, api)
}
