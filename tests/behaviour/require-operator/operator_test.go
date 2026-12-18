// Behaviour tests for `require-operator`. TestSpec runs the require-operator spec itself through
// the spec runner (internal/testsupport/specrun), with the step definitions in steps_test.go; the
// upstream-errors scenario below stays a plain test. Both call the command's API in-process, operator.Main with its arguments, environment and standard streams,
// against the fake GitHub API (internal/testsupport/githubapi) named by GITHUB_API_URL.
// operator.Main is given no runner, so it has no way to run a program through one; noProgram
// checks that its package can't start one any other way either (no os/exec, os, syscall or
// Tackler package among its imports). Setting names are design.md's (Decision 10).
package operator_test

import (
	"bytes"
	"fmt"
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
func noProgram() error {
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "internal", "operator", "*.go"))
	if err != nil || len(files) == 0 {
		return fmt.Errorf("internal/operator's source: %v %v", files, err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if path == "os/exec" || path == "os" || path == "syscall" || (strings.HasPrefix(path, "github.com/tunnel49/tackler/") && !textOnly[path]) {
				return fmt.Errorf("a program could be run: %s imports %s", filepath.Base(name), path)
			}
		}
	}
	return nil
}

// stopped checks "Stopped" as the spec defines it and returns the ::error:: line.
func stopped(res result) (string, error) {
	if res.Code != 1 {
		return "", fmt.Errorf("exit code = %d, want 1 (stopped)\nstdout:\n%s\nstderr:\n%s", res.Code, res.Stdout, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		return "", fmt.Errorf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	return lines[0], noProgram()
}

// noRequest checks that GitHub got no request.
func noRequest(api *githubapi.Server) error {
	if reqs := api.Requests(); len(reqs) > 0 {
		return fmt.Errorf("a request was made to GitHub: %s %s", reqs[0].Method, reqs[0].Path)
	}
	return nil
}

// Scenario: GitHub's refusal reaches the log (upstream-errors)
func TestGitHubsRefusalReachesTheLog(t *testing.T) {
	res, _ := runCheck(t, check{failStatus: http.StatusInternalServerError, failBody: `{"message":"Server Error"}`})
	msg, err := stopped(res)
	if err == nil {
		err = contains("the message", msg, "500", "Server Error")
	}
	if err != nil {
		t.Error(err)
	}
}

// textOnly are Tackler's packages that only build text (they import fmt, io, strings and
// encoding/json), so they can't start a program.
var textOnly = map[string]bool{
	"github.com/tunnel49/tackler/internal/annotate": true,
	"github.com/tunnel49/tackler/internal/ghanswer": true,
}
