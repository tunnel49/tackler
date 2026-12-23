// Behaviour tests for `cancel-plans`, one per scenario of the cancel-plans spec
// (openspec/specs/cancel-plans/spec.md). They call the command's API
// in-process, plancancel.Main with its arguments, environment and standard streams, against the
// fake GitHub API (internal/testsupport/githubapi) named by GITHUB_API_URL.
package cancelplans_test

import (
	"bytes"
	"go/parser"
	"go/token"
	"net"
	"net/http"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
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
	res := result{Code: code, Stdout: stdout.String(), Stderr: stderr.String()}
	// Every run, as the spec's conventions say: no program, and the token shown nowhere.
	noProgram(t)
	tokenNotShown(t, res)
	return res
}

// textOnly are Tackler's packages that only build text, so they can't start a program.
var textOnly = map[string]bool{
	"github.com/tunnel49/tackler/internal/annotate": true,
	"github.com/tunnel49/tackler/internal/ghanswer": true,
}

// noProgram checks that the command can run no program: plancancel.Main takes no runner, and
// its package imports nothing that could start one.
func noProgram(t *testing.T) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "internal", "plancancel", "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("internal/plancancel's source: %v %v", files, err)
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

const planPath = ".github/workflows/plan.yaml"

// withRuns is a fake GitHub API serving runs of plan.yaml on main with the given IDs and statuses.
func withRuns(t *testing.T, statuses map[int64]string) *githubapi.Server {
	t.Helper()
	api := githubapi.New(t)
	for id, status := range statuses {
		api.SetRun(repo, githubapi.Run{ID: id, Path: planPath, HeadBranch: "main", Status: status})
	}
	return api
}

var cancelOf = regexp.MustCompile(`^/repos/tunnel49/tackler/actions/runs/([0-9]+)/cancel$`)

// cancelled are the runs GitHub was asked to cancel, in order, each as often as it was asked,
// checking that every request carries the job's token.
func cancelled(t *testing.T, api *githubapi.Server) []string {
	t.Helper()
	var out []string
	for _, r := range api.Requests() {
		if r.Token != ghToken {
			t.Errorf("%s %s is sent with token %q, want the job's", r.Method, r.Path, r.Token)
		}
		if strings.HasSuffix(r.Path, "/cancel") {
			m := cancelOf.FindStringSubmatch(r.Path)
			if r.Method != http.MethodPost || m == nil {
				t.Errorf("unexpected cancel request %s %s", r.Method, r.Path)
				continue
			}
			out = append(out, m[1])
		}
	}
	return out
}

// sameRuns checks that got holds exactly want, each once, in any order.
func sameRuns(t *testing.T, got []string, want ...string) {
	t.Helper()
	g := slices.Clone(got)
	slices.Sort(g)
	if !slices.Equal(g, want) {
		t.Errorf("runs cancelled = %v, want %v, each once", got, want)
	}
}

// Scenario: Unfinished Plan runs are cancelled
func TestUnfinishedPlanRunsAreCancelled(t *testing.T) {
	api := withRuns(t, map[int64]string{11: "requested", 12: "queued", 13: "waiting", 14: "pending", 15: "in_progress", 16: "completed"})
	api.SetRun(repo, githubapi.Run{ID: 17, Path: ".github/workflows/apply.yaml", Status: "in_progress"})
	res := runCancel(t, api, cancel{})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	sameRuns(t, cancelled(t, api), "11", "12", "13", "14", "15")
	mentions(t, res.Stdout, "11", "12", "13", "14", "15")
}

// Scenario: Another branch's Plan run is left alone
func TestAnotherBranchsPlanRunIsLeftAlone(t *testing.T) {
	api := withRuns(t, map[int64]string{15: "in_progress"})
	api.SetRun(repo, githubapi.Run{ID: 12, Path: planPath, HeadBranch: "feature", Status: "in_progress"})
	res := runCancel(t, api, cancel{})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	sameRuns(t, cancelled(t, api), "15")
	if strings.Contains(res.Stdout, "12") {
		t.Errorf("stdout names run 12:\n%s", res.Stdout)
	}
}

// Scenario: No Plan run to cancel
func TestNoPlanRunToCancel(t *testing.T) {
	api := withRuns(t, map[int64]string{16: "completed"})
	res := runCancel(t, api, cancel{})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	sameRuns(t, cancelled(t, api))
	mentions(t, res.Stdout, "No Setup · Plan run to cancel")
}

// --- Requirement: A Plan run that finishes first is not an error ---

// Scenario: A Plan run finishes before it is cancelled
func TestAPlanRunFinishesBeforeItIsCancelled(t *testing.T) {
	api := withRuns(t, map[int64]string{12: "queued", 15: "in_progress"})
	api.FailPath(http.MethodPost, "/repos/tunnel49/tackler/actions/runs/15/cancel", http.StatusConflict,
		`{"message":"Cannot cancel a workflow run that is completed."}`)
	res := runCancel(t, api, cancel{})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	sameRuns(t, cancelled(t, api), "12", "15")
	mentions(t, res.Stdout, "run 15 had already finished")
}

// --- Requirement: GitHub's refusal stops the command with GitHub's own message ---

const refusal = `{"message":"Resource not accessible by integration","documentation_url":"https://docs.github.com/rest","status":"403"}`

// tokenNotShown checks that the token is on neither stdout nor stderr (the scenarios of GitHub's
// refusals say it again; runCancel checks it for every run).
func tokenNotShown(t *testing.T, res result) {
	t.Helper()
	for where, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr} {
		if strings.Contains(text, ghToken) {
			t.Errorf("the token appears in %s:\n%s", where, text)
		}
	}
}

// Scenario: GitHub refuses to list the Plan runs
func TestGitHubRefusesToListThePlanRuns(t *testing.T) {
	api := withRuns(t, map[int64]string{12: "queued"})
	api.FailPath(http.MethodGet, "/repos/tunnel49/tackler/actions/workflows/plan.yaml/runs", http.StatusForbidden, refusal)
	res := runCancel(t, api, cancel{})
	msg := stopped(t, res)
	mentions(t, msg, "Resource not accessible by integration")
	sameRuns(t, cancelled(t, api))
	tokenNotShown(t, res)
}

// Scenario: GitHub refuses to cancel a Plan run
func TestGitHubRefusesToCancelAPlanRun(t *testing.T) {
	api := withRuns(t, map[int64]string{12: "queued"})
	api.FailPath(http.MethodPost, "/repos/tunnel49/tackler/actions/runs/12/cancel", http.StatusForbidden, refusal)
	res := runCancel(t, api, cancel{})
	msg := stopped(t, res)
	mentions(t, msg, "run 12", "Resource not accessible by integration")
	tokenNotShown(t, res)
}

// Scenario: GitHub can't be reached
func TestGitHubCantBeReached(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := "http://" + l.Addr().String()
	l.Close()
	api := githubapi.New(t)
	res := runCancel(t, api, cancel{env: map[string]string{"GITHUB_API_URL": closed}})
	msg := stopped(t, res)
	mentions(t, msg, "can't list the Setup · Plan runs", "connection refused")
	tokenNotShown(t, res)
}
