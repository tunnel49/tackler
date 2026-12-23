// Behaviour tests for `manual-issue`, one per scenario of
// openspec/changes/archive/2026-12-15-manual-steps-issue/specs/manual-steps-issue/spec.md. They call the command's
// API in-process, manualissue.Main with its working directory, arguments, environment and
// standard streams, against the fake GitHub API (internal/testsupport/githubapi) named by
// GITHUB_API_URL.
package manualissue_test

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/manualissue"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// "A valid run", as the spec's conventions define it.
const (
	repo      = "tunnel49/tackler"
	ghToken   = "ghs_example"
	title     = "Tackler: steps to take by hand"
	label     = "tackler:manual"
	bot       = "github-actions[bot]"
	runURL    = "https://github.com/tunnel49/tackler/actions/runs/555"
	reason    = "App t49-tackler-tracking isn't ready: example-reason"
	stepsFile = "manual-steps.json"
	planning  = `[{"module":"planning","reason":"` + reason + `"}]`
)

// issueRun describes one run: a valid run unless changed.
type issueRun struct {
	steps   *string // manual-steps.json's content; nil: the valid run's; noFile: none
	env     map[string]string
	unset   []string
	noLabel bool // the repository has no label tackler:manual
}

// noFile is a run with no manual-steps.json.
var noFile = new(string)

func steps(s string) *string { return &s }

// result is what one run of manual-issue left.
type result struct {
	Code                    int
	Stdout, Stderr, Summary string
}

// newAPI is the fake GitHub API of a valid run.
func newAPI(t *testing.T, r issueRun) *githubapi.Server {
	t.Helper()
	api := githubapi.New(t)
	api.SetRepo(repo)
	if !r.noLabel {
		api.SetLabel(repo, githubapi.Label{Name: label, Color: "ededed"})
	}
	return api
}

// runIssue runs manual-issue as r describes against api.
func runIssue(t *testing.T, api *githubapi.Server, r issueRun) result {
	t.Helper()
	dir := t.TempDir()
	content := planning
	if r.steps != nil {
		content = *r.steps
	}
	if r.steps != noFile {
		if err := os.WriteFile(filepath.Join(dir, stepsFile), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	summary := filepath.Join(t.TempDir(), "summary")
	env := map[string]string{
		"GITHUB_REPOSITORY":   repo,
		"GITHUB_API_URL":      api.URL(),
		"GITHUB_TOKEN":        ghToken,
		"GITHUB_SERVER_URL":   "https://github.com",
		"GITHUB_RUN_ID":       "555",
		"GITHUB_REF":          "refs/heads/main",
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
	code := manualissue.Main(dir, nil, environ, &stdout, &stderr)
	page, _ := os.ReadFile(summary)
	res := result{Code: code, Stdout: stdout.String(), Stderr: stderr.String(), Summary: string(page)}
	if strings.Contains(res.Stdout+res.Stderr, ghToken) {
		t.Errorf("the token is shown:\nstdout:\n%s\nstderr:\n%s", res.Stdout, res.Stderr)
	}
	return res
}

// ours is the issue of a valid run: open, with the title, opened by the job's bot.
func ours(number int, body string, labels ...string) githubapi.Issue {
	return githubapi.Issue{Number: number, Title: title, Body: body, User: bot, Labels: labels}
}

func succeeded(t *testing.T, res result) {
	t.Helper()
	if res.Code != 0 {
		t.Fatalf("exit code = %d, want 0\nstderr:\n%s", res.Code, res.Stderr)
	}
}

// Requirement: The issue is left alone when stage 2 wasn't planned

// Scenario: Stage 2 not reached
func TestStage2NotReached(t *testing.T) {
	api := newAPI(t, issueRun{})
	api.SetIssue(repo, ours(7, "older"))
	res := runIssue(t, api, issueRun{steps: noFile})
	succeeded(t, res)
	if n := len(api.Requests()); n != 0 {
		t.Errorf("%d requests made, want none: %+v", n, api.Requests())
	}
	if !strings.Contains(res.Stdout, "left as it is") {
		t.Errorf("stdout doesn't say the issue is left as it is:\n%s", res.Stdout)
	}
}

// stopped checks "Stopped" as the spec's conventions define it and returns the ::error:: line.
func stopped(t *testing.T, res result) string {
	t.Helper()
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1 (stopped)\nstderr:\n%s", res.Code, res.Stderr)
	}
	var lines []string
	for _, l := range strings.Split(res.Stderr, "\n") {
		if strings.HasPrefix(l, "::error::") {
			lines = append(lines, l)
		}
	}
	if len(lines) != 1 {
		t.Fatalf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	return lines[0]
}

func noRequest(t *testing.T, api *githubapi.Server) {
	t.Helper()
	if n := len(api.Requests()); n != 0 {
		t.Errorf("%d requests made, want none: %+v", n, api.Requests())
	}
}

// Requirement: Only main's Plan runs touch the issue

// Scenario: A branch's run leaves the issue alone
func TestABranchsRunLeavesTheIssueAlone(t *testing.T) {
	for _, content := range []string{planning, "[]"} {
		t.Run(content, func(t *testing.T) {
			api := newAPI(t, issueRun{})
			api.SetIssue(repo, ours(7, "older"))
			res := runIssue(t, api, issueRun{steps: steps(content), env: map[string]string{"GITHUB_REF": "refs/heads/feature"}})
			succeeded(t, res)
			noRequest(t, api)
			if !strings.Contains(res.Stdout, "left as it is") {
				t.Errorf("stdout doesn't say the issue is left as it is:\n%s", res.Stdout)
			}
		})
	}
}

// Requirement: Bad settings stop before any request

// Scenario: A setting is missing
func TestASettingIsMissing(t *testing.T) {
	for _, name := range []string{"GITHUB_REPOSITORY", "GITHUB_API_URL", "GITHUB_TOKEN", "GITHUB_SERVER_URL", "GITHUB_RUN_ID", "GITHUB_REF", "GITHUB_STEP_SUMMARY"} {
		t.Run(name, func(t *testing.T) {
			api := newAPI(t, issueRun{})
			res := runIssue(t, api, issueRun{unset: []string{name}})
			if msg := stopped(t, res); !strings.Contains(msg, name) {
				t.Errorf("the stop doesn't name %s: %s", name, msg)
			}
			noRequest(t, api)
		})
	}
}

// Scenario: Steps that can't be read
func TestStepsThatCantBeRead(t *testing.T) {
	for _, content := range []string{"not-json", `[{"module":""}]`, `[{"module":"planning"}]`, `{}`} {
		t.Run(content, func(t *testing.T) {
			api := newAPI(t, issueRun{})
			res := runIssue(t, api, issueRun{steps: steps(content)})
			if msg := stopped(t, res); !strings.Contains(msg, stepsFile) {
				t.Errorf("the stop doesn't name %s: %s", stepsFile, msg)
			}
			noRequest(t, api)
		})
	}
}

// issueAddress is the address of issue n of the repository, as the fake gives it.
func issueAddress(n int) string { return "https://github.com/" + repo + "/issues/" + strconv.Itoa(n) }

// onlyIssue is the repository's one issue.
func onlyIssue(t *testing.T, api *githubapi.Server) githubapi.Issue {
	t.Helper()
	issues := api.Issues(repo)
	if len(issues) != 1 {
		t.Fatalf("the repository has %d issues, want 1: %+v", len(issues), issues)
	}
	return issues[0]
}

func hasLine(text, line string) bool {
	return slices.Contains(strings.Split(text, "\n"), line)
}

// Requirement: Open the issue when modules are left out

// Scenario: No issue yet
func TestNoIssueYet(t *testing.T) {
	api := newAPI(t, issueRun{})
	res := runIssue(t, api, issueRun{})
	succeeded(t, res)
	i := onlyIssue(t, api)
	if i.Title != title || i.User != bot || i.State != "open" || !slices.Equal(i.Labels, []string{label}) {
		t.Errorf("issue = %+v, want open, %q, by %s, labelled %s", i, title, bot, label)
	}
	if line := "- `planning`: " + reason; !hasLine(i.Body, line) {
		t.Errorf("the body has no line %q:\n%s", line, i.Body)
	}
	if !strings.Contains(i.Body, runURL) {
		t.Errorf("the body doesn't hold the run's address %s:\n%s", runURL, i.Body)
	}
	for what, text := range map[string]string{"stdout": res.Stdout, "GITHUB_STEP_SUMMARY": res.Summary} {
		if !strings.Contains(text, issueAddress(i.Number)) {
			t.Errorf("%s doesn't name %s:\n%s", what, issueAddress(i.Number), text)
		}
	}
}

// Scenario: Two modules keep their order
func TestTwoModulesKeepTheirOrder(t *testing.T) {
	api := newAPI(t, issueRun{})
	two := `[{"module":"planning","reason":"first"},{"module":"labels","reason":"second"}]`
	succeeded(t, runIssue(t, api, issueRun{steps: steps(two)}))
	b := onlyIssue(t, api).Body
	p, l := strings.Index(b, "- `planning`: first"), strings.Index(b, "- `labels`: second")
	if p < 0 || l < 0 || p > l {
		t.Errorf("the body doesn't hold planning's line before labels':\n%s", b)
	}
}

// Scenario: The label doesn't exist yet
func TestTheLabelDoesntExistYet(t *testing.T) {
	r := issueRun{noLabel: true}
	api := newAPI(t, r)
	succeeded(t, runIssue(t, api, r))
	if i := onlyIssue(t, api); i.Title != title || len(i.Labels) != 0 {
		t.Errorf("issue = %+v, want %q with no label", i, title)
	}
	if labels := api.Labels(repo); len(labels) != 0 {
		t.Errorf("the repository has labels %+v, want none", labels)
	}
}

// Requirement: Update the issue while modules are left out

// Scenario: The issue is updated
func TestTheIssueIsUpdated(t *testing.T) {
	api := newAPI(t, issueRun{})
	api.SetIssue(repo, ours(7, "older"))
	res := runIssue(t, api, issueRun{})
	succeeded(t, res)
	i := onlyIssue(t, api)
	if i.Number != 7 || i.State != "open" || !slices.Equal(i.Labels, []string{label}) {
		t.Errorf("issue = %+v, want issue 7, open, labelled %s", i, label)
	}
	if !hasLine(i.Body, "- `planning`: "+reason) || !strings.Contains(i.Body, runURL) {
		t.Errorf("the body isn't the new steps:\n%s", i.Body)
	}
	for what, text := range map[string]string{"stdout": res.Stdout, "GITHUB_STEP_SUMMARY": res.Summary} {
		if !strings.Contains(text, issueAddress(7)) {
			t.Errorf("%s doesn't name %s:\n%s", what, issueAddress(7), text)
		}
	}
}

// Requirement: Close the issue when nothing is left out

// noWrite checks that no request changed anything.
func noWrite(t *testing.T, api *githubapi.Server) {
	t.Helper()
	for _, r := range api.Requests() {
		if r.Method != http.MethodGet {
			t.Errorf("a request changes something: %s %s %s", r.Method, r.Path, r.Body)
		}
	}
}

// Scenario: Nothing left out closes the issue
func TestNothingLeftOutClosesTheIssue(t *testing.T) {
	api := newAPI(t, issueRun{})
	api.SetIssue(repo, ours(7, "older", label))
	res := runIssue(t, api, issueRun{steps: steps("[]")})
	succeeded(t, res)
	if i := onlyIssue(t, api); i.State != "closed" || i.StateReason != "completed" {
		t.Errorf("issue = %+v, want closed as completed", i)
	}
	for what, text := range map[string]string{"stdout": res.Stdout, "GITHUB_STEP_SUMMARY": res.Summary} {
		if !strings.Contains(text, issueAddress(7)) {
			t.Errorf("%s doesn't name %s:\n%s", what, issueAddress(7), text)
		}
	}
}

// Scenario: Nothing left out and no issue
func TestNothingLeftOutAndNoIssue(t *testing.T) {
	api := newAPI(t, issueRun{})
	succeeded(t, runIssue(t, api, issueRun{steps: steps("[]")}))
	noWrite(t, api)
	if n := len(api.Issues(repo)); n != 0 {
		t.Errorf("the repository has %d issues, want none", n)
	}
}

// Requirement: Only Tackler's own issue is touched

// theirs is an open issue with the title and the label, opened by someone else.
func theirs(number int) githubapi.Issue {
	return githubapi.Issue{Number: number, Title: title, Body: "theirs", User: "someone-else", Labels: []string{label}}
}

// Scenario: Someone else's issue with the title
func TestSomeoneElsesIssueWithTheTitle(t *testing.T) {
	api := newAPI(t, issueRun{})
	api.SetIssue(repo, theirs(3))
	succeeded(t, runIssue(t, api, issueRun{}))
	issues := api.Issues(repo)
	if len(issues) != 2 {
		t.Fatalf("the repository has %d issues, want 2: %+v", len(issues), issues)
	}
	if got := issues[0]; got.Body != "theirs" || got.State != "open" {
		t.Errorf("someone else's issue changed: %+v", got)
	}
	if got := issues[1]; got.User != bot || got.Title != title {
		t.Errorf("new issue = %+v, want %q by %s", got, title, bot)
	}
	for _, r := range api.Requests() {
		if r.Path == "/repos/"+repo+"/issues/3" && r.Method != http.MethodGet {
			t.Errorf("a request changes someone else's issue: %s %s", r.Method, r.Path)
		}
	}
}

// Scenario: Someone else's issue is not closed
func TestSomeoneElsesIssueIsNotClosed(t *testing.T) {
	api := newAPI(t, issueRun{})
	api.SetIssue(repo, theirs(3))
	succeeded(t, runIssue(t, api, issueRun{steps: steps("[]")}))
	if i := onlyIssue(t, api); i.State != "open" {
		t.Errorf("someone else's issue = %+v, want open", i)
	}
	noWrite(t, api)
}

// Requirement: GitHub's refusal stops the command with its message

// Scenario: GitHub refuses to open the issue
func TestGitHubRefusesToOpenTheIssue(t *testing.T) {
	api := newAPI(t, issueRun{})
	api.FailPath(http.MethodPost, "/repos/"+repo+"/issues", http.StatusForbidden, `{"message":"example-refusal"}`)
	msg := stopped(t, runIssue(t, api, issueRun{}))
	for _, want := range []string{"can't open", "example-refusal"} {
		if !strings.Contains(msg, want) {
			t.Errorf("the stop doesn't contain %q: %s", want, msg)
		}
	}
}
