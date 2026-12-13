// Behaviour tests for `require-operator`, one per scenario of the require-operator spec
// (openspec/changes/apply-verifies-the-plan/specs/require-operator/spec.md). They call the
// command's API in-process, operator.Main with its arguments, environment and standard streams,
// against the fake GitHub API (internal/testsupport/githubapi) named by GITHUB_API_URL.
// operator.Main is given no runner, so it has no way to run a program through one; noProgram
// checks that its package can't start one any other way either (no os/exec, os, syscall or
// Tackler package among its imports). Setting names are design.md's (Decision 10).
package operator_test

import (
	"bytes"
	"go/parser"
	"go/token"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/operator"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// "A valid check", as the spec's conventions define it.
const (
	repo    = "tunnel49/tackler"
	login   = "octo"
	ghToken = "ghs_example"
	usage   = "usage: require-operator"
)

// check describes one run: a valid check unless changed.
type check struct {
	args  []string
	actor *string // the person who started the run; nil is octo
	role  string  // octo's role on the repository; "" is admin, "-" is none (404)
	env   map[string]string
	unset []string
	// failStatus, when set, makes the fake API answer every request with it and failBody.
	failStatus int
	failBody   string
}

func ptr(s string) *string { return &s }

// result is what one run of require-operator left.
type result struct {
	Code           int
	Stdout, Stderr string
}

func runCheck(t *testing.T, c check) (result, *githubapi.Server) {
	t.Helper()
	api := githubapi.New(t)
	switch c.role {
	case "":
		api.SetRole(repo, login, "admin")
	case "-":
	default:
		api.SetRole(repo, login, c.role)
	}
	if c.failStatus != 0 {
		api.Fail(c.failStatus, c.failBody)
	}
	actor := login
	if c.actor != nil {
		actor = *c.actor
	}
	env := map[string]string{
		"GITHUB_TRIGGERING_ACTOR": actor,
		"GITHUB_REPOSITORY":       repo,
		"GITHUB_API_URL":          api.URL(),
		"GITHUB_TOKEN":            ghToken,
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
	code := operator.Main(c.args, environ, &stdout, &stderr)
	return result{Code: code, Stdout: stdout.String(), Stderr: stderr.String()}, api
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

// noProgram checks that the command ran no program: operator.Main takes no runner, and its
// package imports nothing that could start a program.
func noProgram(t *testing.T, _ result) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "internal", "operator", "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("internal/operator's source: %v %v", files, err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if path == "os/exec" || path == "os" || path == "syscall" || (strings.HasPrefix(path, "github.com/tunnel49/tackler/") && !textOnly[path]) {
				t.Errorf("a program could be run: %s imports %s", filepath.Base(name), path)
			}
		}
	}
}

// stopped checks "Stopped" as the spec defines it and returns the ::error:: line.
func stopped(t *testing.T, res result) string {
	t.Helper()
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1 (stopped)\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		t.Errorf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	noProgram(t, res)
	if len(lines) == 0 {
		return ""
	}
	return lines[0]
}

func letThrough(t *testing.T, res result) {
	t.Helper()
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	noProgram(t, res)
}

func mentions(t *testing.T, msg string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(msg, p) {
			t.Errorf("message %q does not contain %q", msg, p)
		}
	}
}

func noRequest(t *testing.T, api *githubapi.Server) {
	t.Helper()
	for _, r := range api.Requests() {
		t.Errorf("a request was made to GitHub: %s %s", r.Method, r.Path)
	}
}

// --- Requirement: Check the person who started the run with `require-operator` ---

// Scenario: An operator is let through
func TestAnOperatorIsLetThrough(t *testing.T) {
	res, _ := runCheck(t, check{})
	letThrough(t, res)
	mentions(t, res.Stdout, login, repo, "admin")
}

// Scenario: Wrong arguments to require-operator
func TestWrongArgumentsToRequireOperator(t *testing.T) {
	for _, args := range [][]string{{"octo"}, {"--user=octo"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			res, api := runCheck(t, check{args: args})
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
			noProgram(t, res)
		})
	}
}

// Scenario: A setting is missing for the operator check
func TestASettingIsMissingForTheOperatorCheck(t *testing.T) {
	for _, name := range []string{"GITHUB_TRIGGERING_ACTOR", "GITHUB_TOKEN"} {
		t.Run(name, func(t *testing.T) {
			res, api := runCheck(t, check{unset: []string{name}})
			msg := stopped(t, res)
			mentions(t, msg, name)
			noRequest(t, api)
		})
	}
}

// --- Requirement: Only an Admin or Maintainer may go on ---

// Scenario: A Maintainer is let through
func TestAMaintainerIsLetThrough(t *testing.T) {
	res, _ := runCheck(t, check{role: "maintain"})
	letThrough(t, res)
}

// Scenario: Someone without the role is stopped
func TestSomeoneWithoutTheRoleIsStopped(t *testing.T) {
	for _, role := range []string{"write", "triage", "read"} {
		t.Run(role, func(t *testing.T) {
			res, _ := runCheck(t, check{role: role})
			msg := stopped(t, res)
			mentions(t, msg, "octo is not an operator of tunnel49/tackler", role, "needs admin or maintain")
		})
	}
}

// Scenario: Someone GitHub doesn't know is stopped
func TestSomeoneGitHubDoesntKnowIsStopped(t *testing.T) {
	res, _ := runCheck(t, check{role: "-"})
	msg := stopped(t, res)
	mentions(t, msg, "octo is not an operator of tunnel49/tackler", "none")
}

// Scenario: A bot is stopped without asking
func TestABotIsStoppedWithoutAsking(t *testing.T) {
	res, api := runCheck(t, check{actor: ptr("github-actions[bot]")})
	msg := stopped(t, res)
	mentions(t, msg, "is not an operator of tunnel49/tackler")
	noRequest(t, api)
}

// --- Requirement: Only the person's role is read, with the job's token ---

// Scenario: Only the role is read
func TestOnlyTheRoleIsRead(t *testing.T) {
	res, api := runCheck(t, check{})
	letThrough(t, res)
	reqs := api.Requests()
	if len(reqs) != 1 {
		t.Fatalf("the fake API received %d requests, want exactly 1: %+v", len(reqs), reqs)
	}
	r := reqs[0]
	if r.Method != http.MethodGet || r.Path != "/repos/tunnel49/tackler/collaborators/octo/permission" {
		t.Errorf("request = %s %s, want a read of octo's permission on tunnel49/tackler", r.Method, r.Path)
	}
	if r.Token != ghToken {
		t.Errorf("the request is made with token %q (Authorization %q), want %q", r.Token, r.Authorization, ghToken)
	}
}

// Scenario: The token is not shown by the operator check
func TestTheTokenIsNotShownByTheOperatorCheck(t *testing.T) {
	for name, c := range map[string]check{"let through": {}, "stopped, role read": {role: "read"}} {
		t.Run(name, func(t *testing.T) {
			res, _ := runCheck(t, c)
			for where, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr} {
				if strings.Contains(text, ghToken) {
					t.Errorf("the token appears in %s:\n%s", where, text)
				}
			}
		})
	}
}

// --- Requirement: A role that can't be read stops the run ---

// Scenario: GitHub can't be read for the role
func TestGitHubCantBeReadForTheRole(t *testing.T) {
	for name, c := range map[string]check{
		"status 500": {failStatus: http.StatusInternalServerError, failBody: `{"message":"Server Error"}`},
		"not JSON":   {failStatus: http.StatusOK, failBody: "<html>not json</html>"},
	} {
		t.Run(name, func(t *testing.T) {
			res, _ := runCheck(t, c)
			msg := stopped(t, res)
			mentions(t, msg, "can't read the role of octo on tunnel49/tackler")
		})
	}
}

// Scenario: GitHub's refusal reaches the log (upstream-errors)
func TestGitHubsRefusalReachesTheLog(t *testing.T) {
	res, _ := runCheck(t, check{failStatus: http.StatusInternalServerError, failBody: `{"message":"Server Error"}`})
	msg := stopped(t, res)
	mentions(t, msg, "500", "Server Error")
}

// textOnly are Tackler's packages that only build text (they import fmt, io, strings and
// encoding/json), so they can't start a program.
var textOnly = map[string]bool{
	"github.com/tunnel49/tackler/internal/annotate": true,
	"github.com/tunnel49/tackler/internal/ghanswer": true,
}
