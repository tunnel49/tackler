package planid_test

// Scenarios of `plan-id check-run`, and those that concern the command as a whole.

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// refusedCheck checks a refused check-run (no tofu/ is ever there) and returns its message.
func refusedCheck(t *testing.T, res inproc.Result, initial string) string {
	t.Helper()
	msg := refused(t, res, initial, nil)
	if got := listFiles(t, res.Dir); len(got) != 0 {
		t.Errorf("files created in the working directory: %q", got)
	}
	return msg
}

// --- Requirement: Check a plan ID with `plan-id check-run` and `plan-id open <dir>` ---

// Scenario: An acceptable run is accepted
func TestAnAcceptableRunIsAccepted(t *testing.T) {
	res, _ := runCheck(t, check{})
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "run=555")
}

// Scenario: Wrong arguments to plan-id
func TestWrongArgumentsToPlanID(t *testing.T) {
	checkout := map[string]string{
		"tofu/2-project-factory/main.tf":        mainTF,
		"fetched/plan-meta.json":                "{}\n",
		"fetched/2-project-factory/plan.tfplan": "saved plan of 2-project-factory",
		"fetched/2-project-factory/" + lockFile: "lock of 2-project-factory",
		"fetched/2-project-factory/" + provider: "provider binary of 2-project-factory",
	}
	for _, args := range [][]string{
		{},
		{"seal", "tofu"},
		{"check-run", "run.json"},
		{"open"},
		{"open", "a", "b"},
		{"-h"},
		{"--help"},
		{"check-run", "--verbose"},
		{"-check-run"},
		{"open", "-fetched"},
		{"open", "--", "fetched"},
		{"open", "fetched", "-v"},
	} {
		t.Run(strings.Join(append([]string{"plan-id"}, args...), " "), func(t *testing.T) {
			api := githubapi.New(t)
			api.SetRun(repo, acceptableRun())
			fake := gitCheckout(t, nil)
			res := inproc.Invoke(t, inproc.Invocation{
				Env: map[string]string{
					"PLAN_ID":           checkID,
					"GITHUB_REPOSITORY": repo,
					"GITHUB_API_URL":    api.URL(),
					"GITHUB_TOKEN":      ghToken,
				},
				Files: checkout,
				Fake:  fake,
			}, planIDCommand(fake.Runner(), args))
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
			if res.Output != "" {
				t.Errorf("GITHUB_OUTPUT written: %q", res.Output)
			}
			var want []string
			for p := range checkout {
				want = append(want, p)
			}
			got := listFiles(t, res.Dir)
			if len(got) != len(want) {
				t.Errorf("the working directory holds %q, want only what was there before (%q)", got, want)
			}
		})
	}
}

// Scenario: A setting is missing
func TestASettingIsMissing(t *testing.T) {
	for _, name := range []string{"PLAN_ID", "GITHUB_TOKEN"} {
		t.Run("check without "+name, func(t *testing.T) {
			res, api := runCheck(t, check{unset: []string{name}})
			msg := refusedCheck(t, res, "")
			mentions(t, msg, name)
			noRequest(t, api)
		})
	}
	t.Run("open without GITHUB_OUTPUT", func(t *testing.T) {
		o := runOpen(t, open{unset: []string{"GITHUB_OUTPUT"}})
		msg := refused(t, o.Result, "", o.before)
		mentions(t, msg, "GITHUB_OUTPUT")
		noRequest(t, o.api)
	})
}

// --- Requirement: A plan ID is read as people type it ---

// Scenario: A pasted plan ID with spaces and upper case is checked
func TestAPastedPlanIDWithSpacesAndUpperCaseIsChecked(t *testing.T) {
	res, _ := runCheck(t, check{planID: ptr(" main:555:0123456789ABCDEF \n")})
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "run=555")
}

// --- Requirement: Something that is not a plan ID is refused ---

// Scenario: Not a plan ID
func TestNotAPlanID(t *testing.T) {
	for _, id := range []string{
		"yes please",
		"555",
		"555:0123456789abcdef",
		":555:0123456789abcdef",
		"main:555:0123",
		"main:555:0123456789abcdeg",
		"main:abc:0123456789abcdef",
		"main:555:0123456789abcdef0",
		"main:555-0123456789abcdef",
		"a branch:555:0123456789abcdef",
	} {
		t.Run(id, func(t *testing.T) {
			res, api := runCheck(t, check{planID: ptr(id)})
			msg := refusedCheck(t, res, "")
			mentions(t, msg, "is not a plan ID", "<branch>:<run number>:<16 hex digits>")
			noRequest(t, api)
		})
	}
}

// Scenario: A plan ID can't add lines to the log
func TestAPlanIDCantAddLinesToTheLog(t *testing.T) {
	res, api := runCheck(t, check{planID: ptr("x\n::warning::injected")})
	refusedCheck(t, res, "")
	if n := len(strings.Split(strings.TrimSuffix(res.Stderr, "\n"), "\n")); res.Stderr == "" || n != 1 {
		t.Errorf("stderr holds %d lines, want exactly one:\n%s", n, res.Stderr)
	}
	for what, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr} {
		for _, l := range strings.Split(text, "\n") {
			if strings.HasPrefix(l, "::warning::") {
				t.Errorf("a line of %s starts with ::warning:: : %q", what, l)
			}
		}
	}
	noRequest(t, api)
}

// --- Requirement: The Plan run is checked before anything is fetched ---

// Scenario: Only the plan ID's run is read
func TestOnlyThePlanIDsRunIsRead(t *testing.T) {
	res, api := runCheck(t, check{})
	succeeded(t, res)
	reqs := api.Requests()
	if len(reqs) != 1 {
		t.Fatalf("the fake API received %d requests, want exactly 1: %+v", len(reqs), reqs)
	}
	r := reqs[0]
	if r.Method != http.MethodGet || r.Path != "/repos/tunnel49/tackler/actions/runs/555" {
		t.Errorf("the request is %s %s, want a read of run 555 of tunnel49/tackler", r.Method, r.Path)
	}
	if r.Token != ghToken {
		t.Errorf("the request was made with token %q, want %q", r.Token, ghToken)
	}
	onlyGit(t, res)
}

// Scenario: The token is not shown
func TestTheTokenIsNotShown(t *testing.T) {
	cases := map[string]check{
		"valid check":   {},
		"run not found": {noRun: true},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			res, _ := runCheck(t, c)
			if name == "valid check" {
				succeeded(t, res)
			} else {
				refusedCheck(t, res, "")
			}
			for what, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr, "GITHUB_OUTPUT": res.Output} {
				if strings.Contains(text, ghToken) {
					t.Errorf("%s contains the token:\n%s", what, text)
				}
			}
		})
	}
}

// --- Requirement: Each way a Plan run is unacceptable is refused with its own message ---

// runWith is the acceptable run with change applied.
func runWith(change func(r *githubapi.Run)) *githubapi.Run {
	r := acceptableRun()
	change(&r)
	return &r
}

// Scenario: A run started by hand is accepted
func TestARunStartedByHandIsAccepted(t *testing.T) {
	res, _ := runCheck(t, check{run: runWith(func(r *githubapi.Run) { r.Event = "workflow_dispatch" })})
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "run=555")
}

// Scenario: The run is not found
func TestTheRunIsNotFound(t *testing.T) {
	res, _ := runCheck(t, check{noRun: true})
	msg := refusedCheck(t, res, "")
	mentions(t, msg, "plan run 555 not found in tunnel49/tackler")
}

// Scenario: The run is of another repository
func TestTheRunIsOfAnotherRepository(t *testing.T) {
	res, _ := runCheck(t, check{run: runWith(func(r *githubapi.Run) { r.Repository = "tunnel49/other" })})
	msg := refusedCheck(t, res, "")
	mentions(t, msg, "run 555 is of tunnel49/other, not tunnel49/tackler")
}

// Scenario: The run is not a Plan run
func TestTheRunIsNotAPlanRun(t *testing.T) {
	res, _ := runCheck(t, check{run: runWith(func(r *githubapi.Run) { r.Path = ".github/workflows/apply.yaml" })})
	msg := refusedCheck(t, res, "")
	mentions(t, msg, "run 555 is not a Plan run", ".github/workflows/apply.yaml")
}

// Scenario: The run did not plan main
func TestTheRunDidNotPlanMain(t *testing.T) {
	res, _ := runCheck(t, check{planID: ptr("feature:555:0123456789abcdef"), run: runWith(func(r *githubapi.Run) { r.HeadBranch = "feature" })})
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "run=555")
}

// Scenario: A branch's run planned other files than main has
func TestABranchsRunPlannedOtherFilesThanMainHas(t *testing.T) {
	res, _ := runCheck(t, check{planID: ptr("feature:555:0123456789abcdef"), run: runWith(func(r *githubapi.Run) {
		r.HeadBranch, r.HeadSHA, r.HeadTree = "feature", otherCommit, otherTree
	})})
	msg := refusedCheck(t, res, "")
	mentions(t, msg, "main has other files than plan run 555 planned on branch feature", "222233334444", "bbbbccccdddd",
		"merge the branch first, or start Setup · Plan on main and apply its plan ID")
}

// Scenario: The plan ID names another branch than the run's
func TestThePlanIDNamesAnotherBranchThanTheRuns(t *testing.T) {
	for _, branch := range []string{"feature", "Main"} {
		t.Run(branch, func(t *testing.T) {
			res, _ := runCheck(t, check{planID: ptr(branch + ":555:0123456789abcdef")})
			msg := refusedCheck(t, res, "")
			mentions(t, msg, "plan run 555 is of branch main, not "+branch)
		})
	}
}

// Scenario: A run of the merge queue is accepted
func TestARunOfTheMergeQueueIsAccepted(t *testing.T) {
	const branch = "gh-readonly-queue/main/pr-7-0123abcd"
	res, _ := runCheck(t, check{planID: ptr(branch + ":555:0123456789abcdef"), run: runWith(func(r *githubapi.Run) { r.Event, r.HeadBranch = "merge_group", branch })})
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "run=555")
}

// Scenario: The run was not started by a merge or by hand
func TestTheRunWasNotStartedByAMergeOrByHand(t *testing.T) {
	for _, event := range []string{"schedule", "pull_request", "workflow_run", "repository_dispatch"} {
		t.Run(event, func(t *testing.T) {
			res, _ := runCheck(t, check{run: runWith(func(r *githubapi.Run) { r.Event = event })})
			msg := refusedCheck(t, res, "")
			mentions(t, msg, "run 555 was not started by a push, the merge queue or by hand", event)
		})
	}
}

// Scenario: The run has not finished
func TestTheRunHasNotFinished(t *testing.T) {
	for _, status := range []string{"queued", "in_progress"} {
		t.Run(status, func(t *testing.T) {
			res, _ := runCheck(t, check{run: runWith(func(r *githubapi.Run) { r.Status, r.Conclusion = status, "" })})
			msg := refusedCheck(t, res, "")
			mentions(t, msg, "run 555 has not finished")
		})
	}
}

// Scenario: The run did not succeed
func TestTheRunDidNotSucceed(t *testing.T) {
	for _, conclusion := range []string{"failure", "cancelled"} {
		t.Run(conclusion, func(t *testing.T) {
			res, _ := runCheck(t, check{run: runWith(func(r *githubapi.Run) { r.Conclusion = conclusion })})
			msg := refusedCheck(t, res, "")
			mentions(t, msg, "run 555 did not succeed", conclusion)
		})
	}
}

// Scenario: Another commit with the same files is accepted
func TestAnotherCommitWithTheSameFilesIsAccepted(t *testing.T) {
	res, _ := runCheck(t, check{run: runWith(func(r *githubapi.Run) { r.HeadSHA = otherCommit })})
	succeeded(t, res)
	sameLines(t, "GITHUB_OUTPUT", res.Output, "run=555")
}

// Scenario: Main has moved since the plan
func TestMainHasMovedSinceThePlan(t *testing.T) {
	res, _ := runCheck(t, check{run: runWith(func(r *githubapi.Run) { r.HeadSHA, r.HeadTree = otherCommit, otherTree })})
	msg := refusedCheck(t, res, "")
	mentions(t, msg, "main has other files than plan run 555 planned", "222233334444", "bbbbccccdddd", "run Setup · Plan again")
}

// Scenario: GitHub can't be read
func TestGitHubCantBeRead(t *testing.T) {
	cases := map[string]check{
		"status 500":       {failStatus: http.StatusInternalServerError, failBody: `{"message":"Server Error"}`},
		"not JSON":         {run: &githubapi.Run{ID: 555, JSON: "<html>unicorn</html>"}},
		"JSON, not a run":  {run: &githubapi.Run{ID: 555, JSON: `{"message":"hello"}`}},
		"no tree":          {run: runWith(func(r *githubapi.Run) { r.HeadTree = "" })},
		"another run's id": {run: &githubapi.Run{ID: 555, JSON: `{"id":556,"path":".github/workflows/plan.yaml","head_branch":"main","head_sha":"` + commit + `","event":"push","status":"completed","conclusion":"success","repository":{"full_name":"tunnel49/tackler"}}`}},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			res, _ := runCheck(t, c)
			msg := refusedCheck(t, res, "")
			mentions(t, msg, "can't read plan run 555")
		})
	}
}

// Scenario: Apply's own files can't be read
func TestApplysOwnFilesCantBeRead(t *testing.T) {
	res, _ := runCheck(t, check{git: &noTree})
	mentions(t, refusedCheck(t, res, ""), "fatal: not a git repository")
	o := runOpen(t, open{git: &noTree})
	mentions(t, refused(t, o.Result, "", o.before), "fatal: not a git repository")
}

// --- Requirement: A refused plan tells Apply nothing ---

// Scenario: A refused check reports nothing
func TestARefusedCheckReportsNothing(t *testing.T) {
	earlier := "earlier=kept\n"
	res, _ := runCheck(t, check{output: earlier, run: runWith(func(r *githubapi.Run) { r.HeadSHA, r.HeadTree = otherCommit, otherTree })})
	refusedCheck(t, res, earlier)
	if res.Output != earlier {
		t.Errorf("GITHUB_OUTPUT = %q, want only %q", res.Output, earlier)
	}
}
