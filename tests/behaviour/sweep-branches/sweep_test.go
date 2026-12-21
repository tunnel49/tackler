// Behaviour tests for `sweep-branches`, one per scenario of the branch-sweep spec
// (openspec/specs/branch-sweep/spec.md). They call the command's API in-process,
// branchsweep.Main with its arguments, environment and standard streams, against the fake
// GitHub API (internal/testsupport/githubapi) named by GITHUB_API_URL.
package sweepbranches_test

import (
	"bytes"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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

// deleted are the branches GitHub was asked to delete, in order, each as often as it was asked,
// checking that every request carries the job's token.
func deleted(t *testing.T, api *githubapi.Server) []string {
	t.Helper()
	var out []string
	for _, r := range api.Requests() {
		if r.Token != ghToken {
			t.Errorf("%s %s is sent with token %q, want the job's", r.Method, r.Path, r.Token)
		}
		if r.Method == http.MethodDelete {
			name, ok := strings.CutPrefix(r.Path, "/repos/"+repo+"/git/refs/heads/")
			if !ok {
				t.Errorf("unexpected delete %s", r.Path)
				continue
			}
			out = append(out, name)
		}
	}
	return out
}

// sameBranches checks that got holds exactly want, each once, in any order.
func sameBranches(t *testing.T, got []string, want ...string) {
	t.Helper()
	g, w := slices.Clone(got), slices.Clone(want)
	slices.Sort(g)
	slices.Sort(w)
	if !slices.Equal(g, w) {
		t.Errorf("branches deleted = %v, want %v, each once", got, want)
	}
}

// withMain is a fake GitHub API whose repository has its protected default branch, main.
func withMain(t *testing.T) *githubapi.Server {
	t.Helper()
	api := githubapi.New(t)
	api.SetBranch(repo, githubapi.Branch{Name: "main", SHA: "m1", Protected: true})
	return api
}

// Scenario: Nothing to delete
func TestNothingToDelete(t *testing.T) {
	api := withMain(t)
	api.SetBranch(repo, githubapi.Branch{Name: "loose-d", SHA: "d1"})
	res := runSweep(t, api, sweep{})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	sameBranches(t, deleted(t, api))
	mentions(t, res.RunPage, "No branch was deleted")
}

// withEveryCase is the repository of Scenario "Merged pull requests' branches are deleted".
func withEveryCase(t *testing.T) *githubapi.Server {
	t.Helper()
	api := withMain(t)
	for _, b := range []githubapi.Branch{
		{Name: "done-a", SHA: "a1"}, {Name: "done-b", SHA: "b1"}, {Name: "closed-c", SHA: "c1"},
		{Name: "loose-d", SHA: "d1"}, {Name: "pushed-e", SHA: "e2"}, {Name: "open-f", SHA: "f1"},
		{Name: "base-g", SHA: "g1"}, {Name: "kept-h", SHA: "h1", Protected: true},
	} {
		api.SetBranch(repo, b)
	}
	for _, p := range []githubapi.Pull{
		{Number: 1, State: "closed", Merged: true, Head: "done-a", HeadSHA: "a1"},
		{Number: 2, State: "closed", Merged: true, Head: "done-b", HeadSHA: "b1"},
		{Number: 3, State: "closed", Head: "closed-c", HeadSHA: "c1"},
		{Number: 4, State: "closed", Merged: true, Head: "pushed-e", HeadSHA: "e1"},
		{Number: 5, State: "open", Head: "open-f", HeadSHA: "f1"},
		{Number: 6, State: "closed", Merged: true, Head: "base-g", HeadSHA: "g1"},
		{Number: 7, State: "open", Head: "open-f", HeadSHA: "f1", Base: "base-g"},
		{Number: 8, State: "closed", Merged: true, Head: "kept-h", HeadSHA: "h1"},
	} {
		api.SetPull(repo, p)
	}
	return api
}

// Scenario: Merged pull requests' branches are deleted
func TestMergedPullRequestsBranchesAreDeleted(t *testing.T) {
	api := withEveryCase(t)
	res := runSweep(t, api, sweep{})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	sameBranches(t, deleted(t, api), "done-a", "done-b")
}

// --- Requirement: The run page lists what was deleted and what was kept, and why ---

// Scenario: The run page names every branch
func TestTheRunPageNamesEveryBranch(t *testing.T) {
	api := withEveryCase(t)
	res := runSweep(t, api, sweep{})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	// One table row per branch on the run page, one line per row in the log (spec run-log).
	want := map[string][]string{
		"done-a":   {"deleted", "#1"},
		"done-b":   {"deleted", "#2"},
		"kept-h":   {"protected"},
		"open-f":   {"open pull request"},
		"base-g":   {"open pull request"},
		"closed-c": {"closed without merging"},
		"pushed-e": {"changed since the merge"},
		"loose-d":  {"no pull request"},
	}
	for where, text := range map[string]string{"run page": res.RunPage, "log": res.Stdout} {
		for name, parts := range want {
			line := lineWith(text, "`"+name+"`")
			if where == "log" {
				line = lineWith(text, "Branch: "+name)
			}
			if line == "" {
				t.Errorf("the %s has no line for %s:\n%s", where, name, text)
				continue
			}
			mentions(t, line, parts...)
		}
	}
}

// lineWith is the first line of text that holds part, or "".
func lineWith(text, part string) string {
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, part) {
			return l
		}
	}
	return ""
}

// Scenario: More than a hundred branches and pull requests
func TestMoreThanAHundredBranchesAndPullRequests(t *testing.T) {
	api := withMain(t)
	var want []string
	for i := 1; i <= 150; i++ {
		name := "done-" + strconv.Itoa(i)
		api.SetBranch(repo, githubapi.Branch{Name: name, SHA: "s" + strconv.Itoa(i)})
		api.SetPull(repo, githubapi.Pull{Number: i, State: "closed", Merged: true, Head: name, HeadSHA: "s" + strconv.Itoa(i)})
		want = append(want, name)
	}
	res := runSweep(t, api, sweep{})
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
	sameBranches(t, deleted(t, api), want...)
}

// --- Requirement: GitHub's refusal is shown with GitHub's own message ---

const refusal = `{"message":"Resource not accessible by integration","documentation_url":"https://docs.github.com/rest","status":"403"}`

// withMerged is a fake GitHub API with the branches of merged pull requests 1 (done-a) and
// 2 (done-b).
func withMerged(t *testing.T) *githubapi.Server {
	t.Helper()
	api := withMain(t)
	for n, name := range map[int]string{1: "done-a", 2: "done-b"} {
		api.SetBranch(repo, githubapi.Branch{Name: name, SHA: name + "1"})
		api.SetPull(repo, githubapi.Pull{Number: n, State: "closed", Merged: true, Head: name, HeadSHA: name + "1"})
	}
	return api
}

// Scenario: GitHub refuses to list the pull requests
func TestGitHubRefusesToListThePullRequests(t *testing.T) {
	api := withMerged(t)
	api.FailPath(http.MethodGet, "/repos/tunnel49/tackler/pulls", http.StatusForbidden, refusal)
	res := runSweep(t, api, sweep{})
	mentions(t, stopped(t, res), "Resource not accessible by integration")
	sameBranches(t, deleted(t, api))
}

// Scenario: GitHub refuses to delete a branch
func TestGitHubRefusesToDeleteABranch(t *testing.T) {
	api := withMerged(t)
	api.FailPath(http.MethodDelete, "/repos/tunnel49/tackler/git/refs/heads/done-a", http.StatusUnprocessableEntity,
		`{"message":"Cannot delete this branch","status":"422"}`)
	res := runSweep(t, api, sweep{})
	mentions(t, stopped(t, res), "done-a", "Cannot delete this branch")
	sameBranches(t, deleted(t, api), "done-a", "done-b")
	mentions(t, lineWith(res.RunPage, "`done-b`"), "deleted")
}

// Scenario: GitHub can't be reached by sweep-branches
func TestGitHubCantBeReachedBySweepBranches(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	closed := "http://" + l.Addr().String()
	l.Close()
	api := githubapi.New(t)
	res := runSweep(t, api, sweep{env: map[string]string{"GITHUB_API_URL": closed}})
	mentions(t, stopped(t, res), "can't list the branches", "connection refused")
}
