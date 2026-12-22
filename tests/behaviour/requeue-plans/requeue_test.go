// Behaviour tests for `requeue-plans`, one per scenario of the requeue-plans spec
// (openspec/specs/requeue-plans/spec.md). They call the command's API in-process,
// planrequeue.Main with its arguments, environment and standard streams, against the fake
// GitHub API (internal/testsupport/githubapi) named by GITHUB_API_URL.
package requeueplans_test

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

	"github.com/tunnel49/tackler/internal/planrequeue"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// "A valid run", as the spec's conventions define it.
const (
	repo    = "tunnel49/tackler"
	ghToken = "ghs_example"
	usage   = "usage: requeue-plans"
)

// requeue describes one run: a valid run unless changed.
type requeue struct {
	args  []string
	env   map[string]string
	unset []string
}

// result is what one run of requeue-plans left.
type result struct {
	Code           int
	Stdout, Stderr string
}

// runRequeue runs requeue-plans as c describes against api.
func runRequeue(t *testing.T, api *githubapi.Server, c requeue) result {
	t.Helper()
	env := map[string]string{
		"GITHUB_REPOSITORY": repo,
		"GITHUB_API_URL":    api.URL(),
		"GITHUB_TOKEN":      ghToken,
		"GITHUB_RUN_ID":     "17",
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
	code := planrequeue.Main(c.args, environ, &stdout, &stderr)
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

// noProgram checks that the command can run no program: planrequeue.Main takes no runner, and
// its package imports nothing that could start one.
func noProgram(t *testing.T) {
	t.Helper()
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "internal", "planrequeue", "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("internal/planrequeue's source: %v %v", files, err)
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

// tokenNotShown checks that the token is on neither stdout nor stderr.
func tokenNotShown(t *testing.T, res result) {
	t.Helper()
	for where, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr} {
		if strings.Contains(text, ghToken) {
			t.Errorf("the token appears in %s:\n%s", where, text)
		}
	}
}

func noRequest(t *testing.T, api *githubapi.Server) {
	t.Helper()
	for _, r := range api.Requests() {
		t.Errorf("a request was made to GitHub: %s %s", r.Method, r.Path)
	}
}

// --- Requirement: Re-run the Plan runs cancelled since the Apply started with `requeue-plans` ---

// Scenario: Wrong arguments to requeue-plans
func TestWrongArgumentsToRequeuePlans(t *testing.T) {
	for _, args := range [][]string{{"14"}, {"--all"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			api := githubapi.New(t)
			res := runRequeue(t, api, requeue{args: args})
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

// stopped checks "Stopped" as the spec defines it, and returns the ::error:: line.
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

// --- Requirement: requeue-plans checks its settings before any call ---

// Scenario: requeue-plans's settings are missing or malformed (no GITHUB_TOKEN, GITHUB_RUN_ID=latest)
func TestRequeuePlansSettingsAreMissing(t *testing.T) {
	api := githubapi.New(t)
	res := runRequeue(t, api, requeue{unset: []string{"GITHUB_TOKEN"}, env: map[string]string{"GITHUB_RUN_ID": "latest"}})
	mentions(t, stopped(t, res), "GITHUB_TOKEN", "GITHUB_RUN_ID")
	noRequest(t, api)
}

// Scenario: requeue-plans's settings are missing or malformed (GITHUB_REPOSITORY=tackler, GITHUB_API_URL=example-api)
func TestRequeuePlansSettingsAreMalformed(t *testing.T) {
	api := githubapi.New(t)
	res := runRequeue(t, api, requeue{env: map[string]string{"GITHUB_REPOSITORY": "tackler", "GITHUB_API_URL": "example-api"}})
	mentions(t, stopped(t, res), "GITHUB_REPOSITORY", "GITHUB_API_URL")
	noRequest(t, api)
}

const (
	planPath   = ".github/workflows/plan.yaml"
	applyStart = "2026-12-20T10:00:00Z"
)

// withApply is a fake GitHub API serving Apply run 17, which started at applyStart.
func withApply(t *testing.T) *githubapi.Server {
	t.Helper()
	api := githubapi.New(t)
	api.SetRun(repo, githubapi.Run{ID: 17, Path: ".github/workflows/apply.yaml", Status: "in_progress",
		CreatedAt: "2026-12-20T09:59:30Z", StartedAt: applyStart})
	return api
}

// cancelledPlan adds a cancelled Plan run id on main, created at created.
func cancelledPlan(api *githubapi.Server, id int64, created string) {
	api.SetRun(repo, githubapi.Run{ID: id, Path: planPath, HeadBranch: "main", Status: "completed", Conclusion: "cancelled",
		CreatedAt: created, StartedAt: created})
}

var rerunOf = regexp.MustCompile(`^/repos/tunnel49/tackler/actions/runs/([0-9]+)/rerun$`)

// rerun are the runs GitHub was asked to re-run, in order, each as often as it was asked,
// checking that every request carries the job's token.
func rerun(t *testing.T, api *githubapi.Server) []string {
	t.Helper()
	var out []string
	for _, r := range api.Requests() {
		if r.Token != ghToken {
			t.Errorf("%s %s is sent with token %q, want the job's", r.Method, r.Path, r.Token)
		}
		if strings.HasSuffix(r.Path, "/rerun") {
			m := rerunOf.FindStringSubmatch(r.Path)
			if r.Method != http.MethodPost || m == nil {
				t.Errorf("unexpected re-run request %s %s", r.Method, r.Path)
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
		t.Errorf("runs re-run = %v, want %v, each once", got, want)
	}
}

// Scenario: No Plan run to re-run
func TestNoPlanRunToRerun(t *testing.T) {
	api := withApply(t)
	cancelledPlan(api, 12, "2026-12-20T09:58:00Z")
	res := runRequeue(t, api, requeue{})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	sameRuns(t, rerun(t, api))
	mentions(t, res.Stdout, "No Setup · Plan run to re-run")
}

// Scenario: The Plan runs that arrived after the Apply started are re-run
func TestPlanRunsThatArrivedAfterTheApplyStartedAreRerun(t *testing.T) {
	api := withApply(t)
	cancelledPlan(api, 12, "2026-12-20T09:58:00Z")
	cancelledPlan(api, 14, "2026-12-20T10:00:40Z")
	cancelledPlan(api, 15, applyStart)
	api.SetRun(repo, githubapi.Run{ID: 13, Path: planPath, HeadBranch: "main", Status: "completed", Conclusion: "success", CreatedAt: "2026-12-20T09:59:00Z"})
	api.SetRun(repo, githubapi.Run{ID: 16, Path: planPath, HeadBranch: "main", Status: "completed", Conclusion: "success", CreatedAt: "2026-12-20T10:01:00Z"})
	api.SetRun(repo, githubapi.Run{ID: 18, Path: planPath, HeadBranch: "main", Status: "pending", CreatedAt: "2026-12-20T10:02:00Z"})
	res := runRequeue(t, api, requeue{})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	sameRuns(t, rerun(t, api), "14", "15", "16")
	mentions(t, res.Stdout, "14", "15", "16")
}

// Scenario: Another branch's Plan run is not re-run
func TestAnotherBranchsPlanRunIsNotRerun(t *testing.T) {
	api := withApply(t)
	cancelledPlan(api, 15, "2026-12-20T10:00:50Z")
	api.SetRun(repo, githubapi.Run{ID: 14, Path: planPath, HeadBranch: "feature", Status: "completed", Conclusion: "success", CreatedAt: "2026-12-20T10:00:40Z"})
	res := runRequeue(t, api, requeue{})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	sameRuns(t, rerun(t, api), "15")
	if strings.Contains(res.Stdout, "14") {
		t.Errorf("stdout names run 14:\n%s", res.Stdout)
	}
}

// --- Requirement: GitHub's refusal stops requeue-plans with GitHub's own message ---

const refusal = `{"message":"Resource not accessible by integration","documentation_url":"https://docs.github.com/rest","status":"403"}`

// Scenario: GitHub refuses to show the Apply run
func TestGitHubRefusesToShowTheApplyRun(t *testing.T) {
	api := withApply(t)
	cancelledPlan(api, 14, "2026-12-20T10:00:40Z")
	api.FailPath(http.MethodGet, "/repos/tunnel49/tackler/actions/runs/17", http.StatusNotFound, `{"message":"Not Found","status":"404"}`)
	res := runRequeue(t, api, requeue{})
	mentions(t, stopped(t, res), "run 17", "Not Found")
	sameRuns(t, rerun(t, api))
}

// Scenario: GitHub refuses to list the Plan runs to re-run
func TestGitHubRefusesToListThePlanRunsToRerun(t *testing.T) {
	api := withApply(t)
	cancelledPlan(api, 14, "2026-12-20T10:00:40Z")
	api.FailPath(http.MethodGet, "/repos/tunnel49/tackler/actions/workflows/plan.yaml/runs", http.StatusForbidden, refusal)
	res := runRequeue(t, api, requeue{})
	mentions(t, stopped(t, res), "Resource not accessible by integration")
	sameRuns(t, rerun(t, api))
	tokenNotShown(t, res)
}

// Scenario: GitHub refuses to re-run a Plan run
func TestGitHubRefusesToRerunAPlanRun(t *testing.T) {
	api := withApply(t)
	cancelledPlan(api, 14, "2026-12-20T10:00:40Z")
	cancelledPlan(api, 15, "2026-12-20T10:00:50Z")
	api.FailPath(http.MethodPost, "/repos/tunnel49/tackler/actions/runs/14/rerun", http.StatusForbidden, refusal)
	res := runRequeue(t, api, requeue{})
	mentions(t, stopped(t, res), "run 14", "Resource not accessible by integration")
	if got := rerun(t, api); slices.Contains(got, "15") {
		t.Errorf("run 15 was re-run after GitHub refused run 14: %v", got)
	}
	tokenNotShown(t, res)
}

// Scenario: GitHub can't be reached by requeue-plans
func TestGitHubCantBeReachedByRequeuePlans(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := "http://" + l.Addr().String()
	l.Close()
	api := githubapi.New(t)
	res := runRequeue(t, api, requeue{env: map[string]string{"GITHUB_API_URL": closed}})
	mentions(t, stopped(t, res), "connection refused")
}
