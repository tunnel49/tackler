// Behaviour tests for `check-code-owners`, one per scenario of
// openspec/changes/check-code-owners/specs/code-owners-check/spec.md. They call the command's API
// in-process, codeownerscheck.Main with its working directory, arguments, environment and standard
// streams, against the fake GitHub API (internal/testsupport/githubapi) named by GITHUB_API_URL.
package checkcodeowners_test

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/codeownerscheck"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// "A valid run", as the spec's conventions define it.
const (
	self    = "tunnel49/tackler"
	tackler = "tunnel49/tackler"
	loom    = "tunnel49/loom"
	ghToken = "ghs_example"
	title   = "Code owners: copies to check"
	bot     = "github-actions[bot]"
	runURL  = "https://github.com/tunnel49/tackler/actions/runs/555"
	ruleset = 30116132
	owners  = ".github/CODEOWNERS"
	content = "* @tunnel49/maintainers\n"
	list    = "# repositories\n\ntackler:\n  delete_branch_on_merge: true\n\nloom:\n  topics: [loom]\n"
)

// world is the fake GitHub API of a valid run.
func newWorld(t *testing.T) *githubapi.Server {
	t.Helper()
	api := githubapi.New(t)
	api.SetRuleset(self, githubapi.Ruleset{ID: ruleset, Name: "protected-branches", Target: "branch", Enforcement: "active"})
	for repo, names := range map[string][]string{tackler: {"main", "environment/prod"}, loom: {"main", "environment"}} {
		api.SetRepository(repo, githubapi.Repository{DefaultBranch: "main"})
		for _, n := range names {
			covered(api, repo, n)
			api.SetFile(repo, n, owners, content)
		}
	}
	api.SetBranch(loom, githubapi.Branch{Name: "backup/x", SHA: sha(loom, "backup/x"), Protected: true})
	api.SetBranchRules(loom, "backup/x", 999)
	api.SetBranch(loom, githubapi.Branch{Name: "feature/x", SHA: sha(loom, "feature/x")})
	return api
}

func sha(repo, branch string) string { return "c-" + repo + "-" + branch }

// covered adds branch to repo as one the ruleset holds for.
func covered(api *githubapi.Server, repo, branch string) {
	api.SetBranch(repo, githubapi.Branch{Name: branch, SHA: sha(repo, branch), Protected: true})
	api.SetBranchRules(repo, branch, 999, ruleset)
}

// run describes one run: a valid run unless changed.
type run struct {
	repos string // config/github/repos.yaml's content; "" the valid run's; none: no file
	env   map[string]string
	unset []string
	args  []string
}

const none = "\x00none"

// result is what one run left.
type result struct {
	Code                    int
	Stdout, Stderr, Summary string
}

func (r run) do(t *testing.T, api *githubapi.Server) result {
	t.Helper()
	dir := t.TempDir()
	if r.repos != none {
		content := r.repos
		if content == "" {
			content = list
		}
		path := filepath.Join(dir, "config", "github", "repos.yaml")
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	summary := filepath.Join(t.TempDir(), "summary")
	env := map[string]string{
		"GITHUB_REPOSITORY":   self,
		"GITHUB_REF":          "refs/heads/main",
		"GITHUB_API_URL":      api.URL(),
		"GITHUB_TOKEN":        ghToken,
		"GITHUB_SERVER_URL":   "https://github.com",
		"GITHUB_RUN_ID":       "555",
		"GITHUB_STEP_SUMMARY": summary,
	}
	for k, v := range r.env {
		env[k] = v
	}
	for _, name := range r.unset {
		delete(env, name)
	}
	var environ []string
	for k, v := range env {
		environ = append(environ, k+"="+v)
	}
	var stdout, stderr bytes.Buffer
	code := codeownerscheck.Main(dir, r.args, environ, &stdout, &stderr)
	page, _ := os.ReadFile(summary)
	res := result{code, stdout.String(), stderr.String(), string(page)}
	if strings.Contains(res.Stdout+res.Stderr+res.Summary, ghToken) {
		t.Errorf("the token is shown:\n%+v", res)
	}
	return res
}

func valid(t *testing.T, api *githubapi.Server) result {
	t.Helper()
	res := run{}.do(t, api)
	succeeded(t, res)
	return res
}

func succeeded(t *testing.T, res result) {
	t.Helper()
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
}

// stopped checks "Stopped" and returns the ::error:: line.
func stopped(t *testing.T, res result) string {
	t.Helper()
	if res.Code != 1 {
		t.Fatalf("exit code = %d, want 1 (stopped)\nstderr:\n%s", res.Code, res.Stderr)
	}
	lines := strings.Split(strings.TrimSpace(res.Stderr), "\n")
	if len(lines) != 1 || !strings.HasPrefix(lines[0], "::error::") {
		t.Fatalf("stderr is not one ::error:: line:\n%s", res.Stderr)
	}
	return lines[0]
}

func holds(t *testing.T, what, text string, words ...string) {
	t.Helper()
	for _, w := range words {
		if !strings.Contains(text, w) {
			t.Errorf("%s doesn't hold %q:\n%s", what, w, text)
		}
	}
}

// issues are the open issues of tackler with the title.
func issues(api *githubapi.Server) []githubapi.Issue {
	var out []githubapi.Issue
	for _, i := range api.Issues(self) {
		if i.Title == title && i.State == "open" {
			out = append(out, i)
		}
	}
	return out
}

// reported are the lines of the issue's body about a repository.
func reported(t *testing.T, api *githubapi.Server) []string {
	t.Helper()
	open := issues(api)
	if len(open) != 1 {
		t.Fatalf("%d open issues with the title, want 1: %+v", len(open), api.Issues(self))
	}
	var out []string
	for _, l := range strings.Split(open[0].Body, "\n") {
		if strings.HasPrefix(l, "- ") {
			out = append(out, l)
		}
	}
	return out
}

// onlyLine checks that the issue has exactly one line, holding words.
func onlyLine(t *testing.T, api *githubapi.Server, words ...string) {
	t.Helper()
	lines := reported(t, api)
	if len(lines) != 1 {
		t.Fatalf("lines = %q, want one", lines)
	}
	holds(t, "the line", lines[0], words...)
}

func noIssue(t *testing.T, api *githubapi.Server) {
	t.Helper()
	if n := len(api.Issues(self)); n != 0 {
		t.Errorf("%d issues, want none: %+v", n, api.Issues(self))
	}
}

func ours(number int, body string) githubapi.Issue {
	return githubapi.Issue{Number: number, Title: title, Body: body, User: bot}
}

func writes(api *githubapi.Server) []githubapi.Request {
	var out []githubapi.Request
	for _, r := range api.Requests() {
		if r.Method != http.MethodGet {
			out = append(out, r)
		}
	}
	return out
}

// --- 1. What a copy is compared with

// Scenario: A branch without the file
func TestBranchWithoutFile(t *testing.T) {
	api := newWorld(t)
	api.DeleteFile(loom, "environment", owners)
	succeeded(t, run{}.do(t, api))
	onlyLine(t, api, "loom", "environment", "missing", "https://github.com/tunnel49/loom/tree/environment")
}

// Scenario: A branch with another file
func TestBranchWithAnotherFile(t *testing.T) {
	api := newWorld(t)
	api.SetFile(tackler, "environment/prod", owners, content+"/docs @someone\n")
	valid(t, api)
	onlyLine(t, api, "tackler", "environment/prod", "differs", "https://github.com/tunnel49/tackler/blob/environment/prod/.github/CODEOWNERS")
}

// Scenario: No file on the default branch
func TestNoFileOnDefaultBranch(t *testing.T) {
	api := newWorld(t)
	api.DeleteFile(loom, "main", owners)
	valid(t, api)
	onlyLine(t, api, "loom", "main", "missing", "https://github.com/tunnel49/loom/tree/main")

	api = newWorld(t)
	api.DeleteFile(loom, "main", owners)
	api.DeleteFile(loom, "environment", owners)
	valid(t, api)
	lines := reported(t, api)
	if len(lines) != 2 {
		t.Fatalf("lines = %q, want two", lines)
	}
	holds(t, "the first line", lines[0], "loom", "environment", "missing", "https://github.com/tunnel49/loom/tree/environment")
	holds(t, "the second line", lines[1], "loom", "main", "missing", "https://github.com/tunnel49/loom/tree/main")
}

// Scenario: The same content in another place is in order
func TestSameContentElsewhere(t *testing.T) {
	api := newWorld(t)
	api.DeleteFile(loom, "environment", owners)
	api.SetFile(loom, "environment", "CODEOWNERS", content)
	api.DeleteFile(tackler, "environment/prod", owners)
	api.SetFile(tackler, "environment/prod", "docs/CODEOWNERS", content)
	valid(t, api)
	noIssue(t, api)
}

// Scenario: The file GitHub uses is the one compared
func TestFileGitHubUsesIsCompared(t *testing.T) {
	api := newWorld(t)
	api.SetFile(loom, "environment", "CODEOWNERS", content)
	api.SetFile(loom, "environment", owners, "* @other\n")
	valid(t, api)
	onlyLine(t, api, "loom", "environment", "differs", "https://github.com/tunnel49/loom/blob/environment/.github/CODEOWNERS")
}

// Scenario: A branch name with special characters
func TestBranchNameWithSpecialCharacters(t *testing.T) {
	api := newWorld(t)
	covered(api, tackler, "environment/a#b")
	valid(t, api)
	onlyLine(t, api, "environment/a#b", "https://github.com/tunnel49/tackler/tree/environment/a%23b")
}

// --- 2. Which repositories and branches

// Scenario: Only covered branches are checked
func TestOnlyCoveredBranches(t *testing.T) {
	api := newWorld(t)
	api.DeleteFile(loom, "environment", owners)
	api.DeleteFile(tackler, "environment/prod", owners)
	valid(t, api)
	lines := reported(t, api)
	if len(lines) != 2 {
		t.Fatalf("lines = %q, want two", lines)
	}
	holds(t, "the first line", lines[0], "tackler", "environment/prod", "missing")
	holds(t, "the second line", lines[1], "loom", "environment", "missing")
}

// Scenario: A branch added to the ruleset is checked from the next run
func TestBranchAddedToRuleset(t *testing.T) {
	api := newWorld(t)
	api.SetBranch(loom, githubapi.Branch{Name: "release", SHA: sha(loom, "release"), Protected: true})
	api.SetBranchRules(loom, "release", 999)
	valid(t, api)
	noIssue(t, api)
	api.SetBranchRules(loom, "release", 999, ruleset)
	valid(t, api)
	onlyLine(t, api, "loom", "release", "missing")
}

// Scenario: A branch a repository doesn't have is not reported
func TestBranchRepositoryDoesntHave(t *testing.T) {
	api := newWorld(t)
	if err := deleteBranch(api, loom, "environment"); err != nil {
		t.Fatal(err)
	}
	valid(t, api)
	noIssue(t, api)
}

func deleteBranch(api *githubapi.Server, repo, name string) error {
	req, _ := http.NewRequest(http.MethodDelete, api.URL()+"/repos/"+repo+"/git/refs/heads/"+name, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

// Scenario: More than a hundred branches
func TestMoreThanAHundredBranches(t *testing.T) {
	api := newWorld(t)
	for i := 1; i <= 150; i++ {
		n := fmt.Sprintf("a-%d", i)
		api.SetBranch(loom, githubapi.Branch{Name: n, SHA: sha(loom, n), Protected: true})
		api.SetBranchRules(loom, n, 999)
	}
	api.DeleteFile(loom, "environment", owners)
	valid(t, api)
	onlyLine(t, api, "loom", "environment", "missing")
}

// Scenario: The repositories are read from the list
func TestRepositoriesReadFromList(t *testing.T) {
	api := newWorld(t)
	text := "# a comment\n\ntackler:\n  create: {visibility: public}\n  topics: [a]\n\n# more\nloom:\n  delete_branch_on_merge: true\n"
	succeeded(t, run{repos: text}.do(t, api))
	if got := askedAbout(api); strings.Join(got, ",") != "tunnel49/loom,tunnel49/tackler" {
		t.Errorf("asked about %v, want tackler and loom", got)
	}

	own, err := os.ReadFile("../../../config/github/repos.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, l := range strings.Split(string(own), "\n") {
		if l != "" && l[0] != ' ' && l[0] != '#' {
			want = append(want, "tunnel49/"+strings.TrimSuffix(l, ":"))
		}
	}
	api = newWorld(t)
	succeeded(t, run{repos: string(own)}.do(t, api))
	got := askedAbout(api)
	for _, w := range want {
		if !contains(got, w) {
			t.Errorf("never asked about %s: %v", w, got)
		}
	}
	if !contains(got, "tunnel49/dialekt") {
		t.Errorf("never asked about dialekt: %v", got)
	}
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

// askedAbout are the repositories GET /repos/{owner}/{repo} was sent for, sorted.
func askedAbout(api *githubapi.Server) []string {
	var out []string
	for _, r := range api.Requests() {
		parts := strings.Split(strings.TrimPrefix(r.Path, "/repos/"), "/")
		if r.Method == http.MethodGet && len(parts) == 2 {
			out = append(out, parts[0]+"/"+parts[1])
		}
	}
	for i := range out {
		for j := i + 1; j < len(out); j++ {
			if out[j] < out[i] {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out
}

// Scenario: A line of the list that can't be read
func TestLineOfListThatCantBeRead(t *testing.T) {
	for name, tc := range map[string]struct {
		repos string
		words []string
	}{
		"a stray line":  {list + "- temple\n", []string{"repos.yaml", "- temple"}},
		"only comments": {"# nothing\n", []string{"repos.yaml"}},
		"no file":       {none, []string{"repos.yaml"}},
	} {
		t.Run(name, func(t *testing.T) {
			api := newWorld(t)
			line := stopped(t, run{repos: tc.repos}.do(t, api))
			holds(t, "the message", line, tc.words...)
			if n := len(api.Requests()); n != 0 {
				t.Errorf("%d requests made, want none", n)
			}
		})
	}
}

// --- 3. What can't be read

// Scenario: GitHub refuses to show the ruleset
func TestRulesetRefused(t *testing.T) {
	api := newWorld(t)
	api.SetIssue(self, ours(7, "older"))
	api.FailPath(http.MethodGet, "/repos/tunnel49/tackler/rulesets/30116132", 404, `{"message":"Not Found"}`)
	line := stopped(t, run{}.do(t, api))
	holds(t, "the message", line, "30116132", "Not Found")
	unchanged(t, api)
}

func unchanged(t *testing.T, api *githubapi.Server) {
	t.Helper()
	got := api.Issues(self)
	if len(got) != 1 || got[0].Body != "older" || got[0].State != "open" {
		t.Errorf("the issue changed: %+v", got)
	}
	if w := writes(api); len(w) != 0 {
		t.Errorf("writes: %+v", w)
	}
}

// Case: GitHub can't be reached for the ruleset, and the message holds the reason
func TestRulesetUnreachable(t *testing.T) {
	api := newWorld(t)
	api.SetIssue(self, ours(7, "older"))
	// Nothing listens on port 1: GitHub can't be reached.
	res := run{env: map[string]string{"GITHUB_API_URL": "http://127.0.0.1:1"}}.do(t, api)
	holds(t, "the message", stopped(t, res), "30116132", "can't be reached")
	unchanged(t, api)
}

// Scenario: A ruleset that covers nothing
func TestRulesetCoversNothing(t *testing.T) {
	api := newWorld(t)
	api.SetIssue(self, ours(7, "older"))
	for _, b := range []struct{ repo, name string }{{tackler, "main"}, {tackler, "environment/prod"}, {loom, "main"}, {loom, "environment"}} {
		api.SetBranchRules(b.repo, b.name, 999)
	}
	holds(t, "the message", stopped(t, run{}.do(t, api)), "30116132")
	unchanged(t, api)
}

// Scenario: A repository that can't be read
func TestRepositoryCantBeRead(t *testing.T) {
	api := newWorld(t)
	api.DeleteFile(loom, "environment", owners)
	api.FailPath(http.MethodGet, "/repos/tunnel49/tackler", 404, `{"message":"Not Found"}`)
	valid(t, api)
	lines := reported(t, api)
	if len(lines) != 2 {
		t.Fatalf("lines = %q, want two", lines)
	}
	holds(t, "the first line", lines[0], "tackler", "not checked", "`", "Not Found", "https://github.com/tunnel49/tackler")
	holds(t, "the second line", lines[1], "loom", "environment", "missing")
}

// Scenario: Branches that can't be listed
func TestBranchesCantBeListed(t *testing.T) {
	api := newWorld(t)
	api.FailPath(http.MethodGet, "/repos/tunnel49/loom/branches", 502, `{"message":"Server Error"}`)
	valid(t, api)
	onlyLine(t, api, "loom", "not checked", "Server Error", "https://github.com/tunnel49/loom")
}

// Scenario: A branch's file that can't be read
func TestBranchFileCantBeRead(t *testing.T) {
	api := newWorld(t)
	api.FailFiles(loom, "environment", 403, `{"message":"example-refusal"}`)
	valid(t, api)
	onlyLine(t, api, "loom", "environment", "not checked", "example-refusal", "https://github.com/tunnel49/loom/tree/environment")
}

// Scenario: A branch's rules that can't be read
func TestBranchRulesCantBeRead(t *testing.T) {
	api := newWorld(t)
	api.FailPath(http.MethodGet, "/repos/tunnel49/loom/rules/branches/environment", 502, `{"message":"Server Error"}`)
	valid(t, api)
	onlyLine(t, api, "loom", "environment", "not checked", "Server Error", "https://github.com/tunnel49/loom/tree/environment")
}

// Scenario: The default branch's file can't be read
func TestDefaultBranchFileCantBeRead(t *testing.T) {
	api := newWorld(t)
	api.FailFiles(loom, "main", 403, `{"message":"example-refusal"}`)
	valid(t, api)
	onlyLine(t, api, "loom", "not checked", "example-refusal", "https://github.com/tunnel49/loom")
	if l := reported(t, api)[0]; strings.Contains(l, "environment") || strings.Contains(l, "/tree/") {
		t.Errorf("the line is about a branch: %s", l)
	}
}

// Scenario: What isn't checked keeps the issue open
func TestNotCheckedKeepsIssueOpen(t *testing.T) {
	api := newWorld(t)
	api.SetIssue(self, ours(7, "older"))
	api.FailFiles(loom, "environment", 403, `{"message":"example-refusal"}`)
	valid(t, api)
	if got := issues(api); len(got) != 1 || got[0].Number != 7 {
		t.Errorf("open issues = %+v, want number 7", got)
	}
}

// --- 4. The issue

// Scenario: The issue is opened
func TestIssueOpened(t *testing.T) {
	api := newWorld(t)
	api.DeleteFile(loom, "environment", owners)
	res := valid(t, api)
	open := issues(api)
	if len(open) != 1 || len(open[0].Labels) != 0 {
		t.Fatalf("open issues = %+v, want one without a label", open)
	}
	holds(t, "the body", open[0].Body, runURL)
	url := "https://github.com/tunnel49/tackler/issues/1"
	holds(t, "stdout", res.Stdout, url)
	holds(t, "the run page", res.Summary, url)
}

// Scenario: The issue is updated
func TestIssueUpdated(t *testing.T) {
	api := newWorld(t)
	api.SetIssue(self, ours(7, "- `tackler` `environment/prod` missing\n"))
	api.DeleteFile(loom, "environment", owners)
	res := valid(t, api)
	onlyLine(t, api, "loom", "environment", "missing")
	holds(t, "the body", issues(api)[0].Body, runURL)
	for _, r := range writes(api) {
		if r.Method == http.MethodPost {
			t.Errorf("an issue was opened: %+v", r)
		}
	}
	url := "https://github.com/tunnel49/tackler/issues/7"
	holds(t, "stdout", res.Stdout, url)
	holds(t, "the run page", res.Summary, url)
}

// Scenario: The issue is closed
func TestIssueClosed(t *testing.T) {
	api := newWorld(t)
	api.SetIssue(self, ours(7, "older"))
	res := valid(t, api)
	got := api.Issues(self)
	if len(got) != 1 || got[0].State != "closed" || got[0].StateReason != "completed" {
		t.Errorf("issues = %+v, want one closed as completed", got)
	}
	url := "https://github.com/tunnel49/tackler/issues/7"
	holds(t, "stdout", res.Stdout, url)
	holds(t, "the run page", res.Summary, url)
}

// Scenario: Nothing to say
func TestNothingToSay(t *testing.T) {
	api := newWorld(t)
	res := valid(t, api)
	if res.Stdout != "" || res.Stderr != "" || res.Summary != "" {
		t.Errorf("output isn't empty: %+v", res)
	}
	if w := writes(api); len(w) != 0 {
		t.Errorf("writes: %+v", w)
	}
}

// Scenario: GitHub refuses to open the issue
func TestIssueRefused(t *testing.T) {
	api := newWorld(t)
	api.DeleteFile(loom, "environment", owners)
	api.FailPath(http.MethodPost, "/repos/tunnel49/tackler/issues", 403, `{"message":"example-refusal"}`)
	holds(t, "the message", stopped(t, run{}.do(t, api)), "can't open", "example-refusal")
}

// Scenario: Only the issue is written
func TestOnlyIssueWritten(t *testing.T) {
	api := newWorld(t)
	api.DeleteFile(loom, "environment", owners)
	valid(t, api)
	api.SetFile(loom, "environment", owners, content)
	valid(t, api)
	w := writes(api)
	if len(w) != 2 || w[0].Method != http.MethodPost || w[0].Path != "/repos/tunnel49/tackler/issues" ||
		w[1].Method != http.MethodPatch || w[1].Path != "/repos/tunnel49/tackler/issues/1" {
		t.Errorf("writes = %+v, want opening and closing the issue", w)
	}
}

// Scenario: Someone else's issue with the title
func TestSomeoneElsesIssue(t *testing.T) {
	api := newWorld(t)
	other := githubapi.Issue{Number: 3, Title: title, Body: "theirs", User: "someone-else"}
	api.SetIssue(self, other)
	valid(t, api)
	api.DeleteFile(loom, "environment", owners)
	valid(t, api)
	got := api.Issues(self)
	if len(got) != 2 {
		t.Fatalf("issues = %+v, want theirs and a new one", got)
	}
	if got[0].Body != "theirs" || got[0].State != "open" {
		t.Errorf("their issue changed: %+v", got[0])
	}
	if got[1].User != bot {
		t.Errorf("the new issue is by %q", got[1].User)
	}
}

// --- 5. How it is started

// Scenario: A branch's run leaves the issue alone
func TestBranchRunLeavesIssueAlone(t *testing.T) {
	api := newWorld(t)
	res := run{env: map[string]string{"GITHUB_REF": "refs/heads/feature"}}.do(t, api)
	succeeded(t, res)
	if n := len(api.Requests()); n != 0 {
		t.Errorf("%d requests made, want none", n)
	}
	holds(t, "stdout", res.Stdout, "left as it is")
}

// Scenario: Settings are missing
func TestSettingsMissing(t *testing.T) {
	api := newWorld(t)
	line := stopped(t, run{unset: []string{"GITHUB_TOKEN", "GITHUB_API_URL"}}.do(t, api))
	holds(t, "the message", line, "GITHUB_TOKEN", "GITHUB_API_URL")
	if n := len(api.Requests()); n != 0 {
		t.Errorf("%d requests made, want none", n)
	}
}

// Scenario: Wrong arguments
func TestWrongArguments(t *testing.T) {
	api := newWorld(t)
	res := run{args: []string{"loom"}}.do(t, api)
	if res.Code != 2 {
		t.Errorf("exit code = %d, want 2", res.Code)
	}
	holds(t, "stderr", res.Stderr, "usage: check-code-owners")
	if n := len(api.Requests()); n != 0 {
		t.Errorf("%d requests made, want none", n)
	}
}
