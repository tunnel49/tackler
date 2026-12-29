package githubprovider_test

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// environmentHeader starts every environment configuration: a label configuration's provider.
const environmentHeader = `terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
  }
}

variable "token" {
  type      = string
  ephemeral = true
}

provider "github" {
  owner = "tunnel49"
  token = var.token
}
`

// environmentConfig is the spec's "environment configuration" without its import block: the
// environment name in repository tackler, with reviewers and branches given as HCL lists; no
// branches (an empty string) leaves the attribute out.
func environmentConfig(name, reviewers, branches string) string {
	s := environmentHeader + `
resource "github_repository_environment" "approve" {
  repository          = "tackler"
  name                = "` + name + `"
  reviewers           = ` + reviewers + `
  prevent_self_review = false
  admins_can_bypass   = false
`
	if branches != "" {
		s += "  branches            = " + branches + "\n"
	}
	return s + "}\n"
}

// environmentImport is the environment configuration with an import block taking id into it.
func environmentImport(id string) string {
	return environmentConfig("approve", `["example-owner"]`, `["main"]`) + `
import {
  to = github_repository_environment.approve
  id = "` + id + `"
}
`
}

// approveEnvironment is the environment approve exactly as the environment configuration has it.
func approveEnvironment() githubapi.Environment {
	return githubapi.Environment{Name: "approve", Reviewers: []string{"example-owner"}, Custom: true, Branches: []string{"main"}}
}

// newEnvironmentAPI is the fake GitHub API of the environment scenarios: tunnel49/tackler holds
// the environment approve, and the people example-owner and example-second exist.
func newEnvironmentAPI(t *testing.T) *githubapi.Server {
	t.Helper()
	api := newAPI(t)
	api.SetUsers("example-owner", "example-second")
	api.SetEnvironment("tunnel49/tackler", approveEnvironment())
	return api
}

// importedEnvironment is a work directory whose state holds github_repository_environment.approve,
// imported as in "A live environment is taken over without a write".
func importedEnvironment(t *testing.T, api *githubapi.Server) *workDir {
	t.Helper()
	w := newWorkDir(t, environmentImport("tackler/approve")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	return w
}

// environmentChange fails the test unless the plan's only change is of github_repository_environment.approve
// with action, changing the attributes named (none are checked for a create), and returns it.
func environmentChange(t *testing.T, w *workDir, plan, action string, attributes ...string) planChange {
	t.Helper()
	changes := w.proposed(plan)
	if len(changes) != 1 || changes[0].Address != "github_repository_environment.approve" || !slices.Equal(changes[0].Change.Actions, []string{action}) {
		t.Fatalf("the plan proposes %+v, want only %s of github_repository_environment.approve", changes, action)
	}
	if action == "update" {
		if got := changedAttributes(changes[0]); !slices.Equal(got, attributes) {
			t.Errorf("the plan changes %v, want %v", got, attributes)
		}
	}
	return changes[0]
}

// planAndApply plans w reading the live objects and applies the plan.
func planAndApply(t *testing.T, w *workDir, attributes ...string) {
	t.Helper()
	w.must("plan", "-input=false", "-refresh=true", "-out=step", "-var=token=read-token")
	environmentChange(t, w, "step", "update", attributes...)
	w.must("apply", "-input=false", "-var=token=write-token", "step")
}

// noChangeLeft fails the test if a plan reading the live objects proposes a change.
func noChangeLeft(t *testing.T, w *workDir) {
	t.Helper()
	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
	if changes := w.proposed("again"); len(changes) != 0 {
		t.Errorf("a plan reading the live objects proposes %+v, want no change", changes)
	}
}

// liveEnvironment is the environment of tunnel49/tackler now.
func liveEnvironment(t *testing.T, api *githubapi.Server, name string) githubapi.Environment {
	t.Helper()
	got, ok := api.Environment("tunnel49/tackler", name)
	if !ok {
		t.Fatalf("tunnel49/tackler holds no environment %s", name)
	}
	return got
}

// noEnvironmentWrites fails the test if the fake got a write.
func noEnvironmentWrites(t *testing.T, api *githubapi.Server) {
	t.Helper()
	if got := writes(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}

// Scenario: A live environment is taken over without a write
func TestALiveEnvironmentIsTakenOverWithoutAWrite(t *testing.T) {
	api := newEnvironmentAPI(t)
	w := newWorkDir(t, environmentImport("tackler/approve")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")

	changes := w.changes("tfplan")
	if len(changes) != 1 || changes[0].Address != "github_repository_environment.approve" ||
		changes[0].Change.Importing == nil || changes[0].Change.Importing.ID != "tackler/approve" ||
		!slices.Equal(changes[0].Change.Actions, []string{"no-op"}) {
		t.Fatalf("the plan proposes %+v, want only an import of tackler/approve into github_repository_environment.approve with no other change", changes)
	}
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	want := map[string]any{
		"id": "tackler/approve", "repository": "tackler", "name": "approve",
		"reviewers": []any{"example-owner"}, "prevent_self_review": false, "admins_can_bypass": false,
		"branches": []any{"main"},
	}
	if got := w.stateValues("github_repository_environment.approve"); !reflect.DeepEqual(got, want) {
		t.Errorf("the state records github_repository_environment.approve as %v, want %v", got, want)
	}
	noChangeLeft(t, w)
	noEnvironmentWrites(t, api)
}

// failedEnvironmentPlan plans w, which must fail, and returns its message, line breaks taken
// out, after checking that no write was made and the state holds no environment.
func failedEnvironmentPlan(t *testing.T, w *workDir, api *githubapi.Server) string {
	t.Helper()
	out, code := w.tofu("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	if state, code := w.tofu("state", "list"); code == 0 && strings.Contains(state, "github_repository_environment") {
		t.Errorf("the state lists %q, want no github_repository_environment", state)
	}
	noEnvironmentWrites(t, api)
	return out
}

// Scenario: An environment import that finds nothing fails
func TestAnEnvironmentImportThatFindsNothingFails(t *testing.T) {
	for id, want := range map[string][]string{
		"tackler/other": {"other", "tunnel49/tackler"},
		"approve":       {"<repository>/<environment>"},
	} {
		t.Run(id, func(t *testing.T) {
			api := newEnvironmentAPI(t)
			w := newWorkDir(t, environmentImport(id)).at(api)
			w.must("init", "-input=false")
			holds(t, failedEnvironmentPlan(t, w, api), want...)
		})
	}
}

// Scenario: A setting Tackler doesn't manage is named
func TestASettingTacklerDoesNotManageIsNamed(t *testing.T) {
	for setting, c := range map[string]struct {
		change func(*githubapi.Environment)
		want   string
	}{
		"wait timer": {func(e *githubapi.Environment) { e.WaitTimer = 30 }, "wait timer of 30 minutes"},
		"team":       {func(e *githubapi.Environment) { e.Teams = []string{"example-team"} }, "team example-team"},
		"tag":        {func(e *githubapi.Environment) { e.Tags = []string{"v*"} }, "tag v*"},
		"protected": {func(e *githubapi.Environment) {
			e.Custom, e.Branches = false, nil
			e.ProtectedOnly = true
		}, "only protected branches"},
		"rule": {func(e *githubapi.Environment) { e.OtherRules = []string{"example_rule"} }, "type example_rule"},
	} {
		t.Run(setting, func(t *testing.T) {
			api := newEnvironmentAPI(t)
			live := approveEnvironment()
			c.change(&live)
			api.SetEnvironment("tunnel49/tackler", live)
			w := newWorkDir(t, environmentImport("tackler/approve")).at(api)
			w.must("init", "-input=false")
			holds(t, failedEnvironmentPlan(t, w, api), "approve", "tunnel49/tackler", c.want)
		})
	}
}

// Scenario: A setting Tackler doesn't manage is named
// (an environment already in the state stays there.)
func TestASettingTacklerDoesNotManageKeepsTheEnvironmentInTheState(t *testing.T) {
	api := newEnvironmentAPI(t)
	w := importedEnvironment(t, api)
	live := approveEnvironment()
	live.WaitTimer = 30
	api.SetEnvironment("tunnel49/tackler", live)
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	holds(t, out, "approve", "tunnel49/tackler", "wait timer of 30 minutes")
	if w.stateValues("github_repository_environment.approve") == nil {
		t.Error("the state no longer holds github_repository_environment.approve, want it kept")
	}
	noEnvironmentWrites(t, api)
}

// Scenario: A hidden repository fails the environment's read
func TestAHiddenRepositoryFailsTheEnvironmentsRead(t *testing.T) {
	api := newEnvironmentAPI(t)
	w := importedEnvironment(t, api)
	api.HideRepo("tunnel49/tackler")
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	holds(t, out, "tunnel49/tackler", "can't be seen")
	if w.stateValues("github_repository_environment.approve") == nil {
		t.Error("the state no longer holds github_repository_environment.approve, want it kept")
	}
}

// Scenario: An environment deleted by hand is made again
func TestAnEnvironmentDeletedByHandIsMadeAgain(t *testing.T) {
	api := newEnvironmentAPI(t)
	w := importedEnvironment(t, api)
	api.DeleteEnvironment("tunnel49/tackler", "approve")
	w.write(environmentConfig("approve", `["example-owner"]`, `["main"]`))
	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
	environmentChange(t, w, "again", "create")
}

// Scenario: An environment changed by hand is set back
func TestAnEnvironmentChangedByHandIsSetBack(t *testing.T) {
	api := newEnvironmentAPI(t)
	w := importedEnvironment(t, api)
	api.SetEnvironment("tunnel49/tackler", githubapi.Environment{
		Name: "approve", Reviewers: []string{"example-owner", "example-second"},
		AdminsCanBypass: true, PreventSelfReview: true, Custom: true, Branches: []string{"other"},
	})
	planAndApply(t, w, "admins_can_bypass", "branches", "prevent_self_review", "reviewers")
	if got := liveEnvironment(t, api, "approve"); !reflect.DeepEqual(got, approveEnvironment()) {
		t.Errorf("the environment is %+v, want %+v", got, approveEnvironment())
	}
	noChangeLeft(t, w)
}

// Scenario: An environment stays protected while it changes
func TestAnEnvironmentStaysProtectedWhileItChanges(t *testing.T) {
	api := newEnvironmentAPI(t)
	w := importedEnvironment(t, api)
	w.write(environmentConfig("approve", `["example-owner", "example-second"]`, `["main", "release/*"]`))
	planAndApply(t, w, "branches", "reviewers")

	history := api.EnvironmentHistory("tunnel49/tackler", "approve")
	if len(history) == 0 {
		t.Fatal("the fake GitHub API recorded no write of the environment")
	}
	for i, e := range history {
		switch {
		case e == nil:
			t.Errorf("after request %d the environment is missing", i)
		case !slices.Contains(e.Reviewers, "example-owner"):
			t.Errorf("after request %d the environment has the reviewers %v, want example-owner among them", i, e.Reviewers)
		case e.AdminsCanBypass:
			t.Errorf("after request %d administrators can bypass the environment", i)
		case !e.Custom || e.ProtectedOnly:
			t.Errorf("after request %d the environment is open to every branch or the protected ones", i)
		case slices.ContainsFunc(e.Branches, func(b string) bool { return b != "main" && b != "release/*" }):
			t.Errorf("after request %d the environment is open to the branches %v, want only main and release/*", i, e.Branches)
		}
	}
	want := approveEnvironment()
	want.Reviewers = []string{"example-owner", "example-second"}
	want.Branches = []string{"main", "release/*"}
	if got := liveEnvironment(t, api, "approve"); !reflect.DeepEqual(got, want) {
		t.Errorf("the environment is %+v, want %+v", got, want)
	}
}

// Scenario: Branches are listed or left out
func TestBranchesAreListedOrLeftOut(t *testing.T) {
	api := newEnvironmentAPI(t)
	w := importedEnvironment(t, api)

	w.write(environmentConfig("approve", `["example-owner"]`, ""))
	planAndApply(t, w, "branches")
	if got := liveEnvironment(t, api, "approve"); !got.AllBranches() {
		t.Errorf("the environment is %+v, want every branch allowed", got)
	}
	noChangeLeft(t, w)

	w.write(environmentConfig("approve", `["example-owner"]`, `["main"]`))
	planAndApply(t, w, "branches")
	if got := liveEnvironment(t, api, "approve"); !reflect.DeepEqual(got, approveEnvironment()) {
		t.Errorf("the environment is %+v, want %+v", got, approveEnvironment())
	}
	noChangeLeft(t, w)
}

// Scenario: An environment needs no reviewer
func TestAnEnvironmentNeedsNoReviewer(t *testing.T) {
	api := newEnvironmentAPI(t)
	w := importedEnvironment(t, api)
	w.write(environmentConfig("approve", `[]`, `["main"]`))
	planAndApply(t, w, "reviewers")
	want := approveEnvironment()
	want.Reviewers = nil
	if got := liveEnvironment(t, api, "approve"); !reflect.DeepEqual(got, want) {
		t.Errorf("the environment is %+v, want %+v", got, want)
	}
	noChangeLeft(t, w)
}

// Scenario: A reviewer who doesn't exist changes nothing
func TestAReviewerWhoDoesNotExistChangesNothing(t *testing.T) {
	api := newEnvironmentAPI(t)
	w := newWorkDir(t, strings.Replace(environmentImport("tackler/approve"), `["example-owner"]`, `["example-owner", "example-nobody"]`, 1)).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	holds(t, out, "example-nobody")
	noEnvironmentWrites(t, api)
}

// Scenario: A setting GitHub didn't take fails the apply
func TestASettingGitHubDidNotTakeFailsTheApply(t *testing.T) {
	api := newEnvironmentAPI(t)
	live := approveEnvironment()
	live.AdminsCanBypass = true
	api.SetEnvironment("tunnel49/tackler", live)
	api.IgnoreAdminsCanBypass()
	w := newWorkDir(t, environmentImport("tackler/approve")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	holds(t, out, "approve", "tunnel49/tackler", "admins_can_bypass")
}

// Scenario: A refused environment change fails with GitHub's message
func TestARefusedEnvironmentChangeFailsWithGitHubsMessage(t *testing.T) {
	api := newEnvironmentAPI(t)
	live := approveEnvironment()
	live.Reviewers = []string{"example-second"}
	api.SetEnvironment("tunnel49/tackler", live)
	w := newWorkDir(t, environmentImport("tackler/approve")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	api.FailWrites(http.StatusForbidden, `{"message":"Resource not accessible by integration"}`)
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	holds(t, out, "approve", "tunnel49/tackler", "Resource not accessible by integration")
}

// otherConfiguration is the environment configuration without its import block, its name other.
var otherConfiguration = environmentConfig("other", `["example-owner"]`, `["main"]`)

// Scenario: A missing environment is made
func TestAMissingEnvironmentIsMade(t *testing.T) {
	api := newEnvironmentAPI(t)
	w := newWorkDir(t, otherConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	want := approveEnvironment()
	want.Name = "other"
	if got := liveEnvironment(t, api, "other"); !reflect.DeepEqual(got, want) {
		t.Errorf("the environment is %+v, want %+v", got, want)
	}
	if got := w.stateValues("github_repository_environment.approve")["id"]; got != "tackler/other" {
		t.Errorf("the state records the id %v, want tackler/other", got)
	}
	history := api.EnvironmentHistory("tunnel49/tackler", "other")
	if len(history) == 0 {
		t.Fatal("the fake GitHub API recorded no write of the environment")
	}
	for i, e := range history {
		closed := e != nil && e.Custom && len(e.Branches) == 0 && slices.Equal(e.Reviewers, want.Reviewers)
		if e != nil && !closed && !reflect.DeepEqual(*e, want) {
			t.Errorf("after request %d the environment is %+v, want it missing, open to no branch with its reviewers, or as configured", i, *e)
		}
	}
	if got := liveEnvironment(t, api, "approve"); !reflect.DeepEqual(got, approveEnvironment()) {
		t.Errorf("the environment approve is %+v, want it unchanged", got)
	}
}

// Case: GitHub refuses a branch after the environment is made
func TestGitHubRefusesABranchAfterTheEnvironmentIsMade(t *testing.T) {
	api := newEnvironmentAPI(t)
	api.FailPath(http.MethodPost, "/repos/tunnel49/tackler/environments/other/deployment-branch-policies", http.StatusUnprocessableEntity, `{"message":"Validation Failed"}`)
	w := newWorkDir(t, otherConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	holds(t, out, "other", "tunnel49/tackler", "open to no branch", "Delete the environment on GitHub before the next try")
	got := liveEnvironment(t, api, "other")
	if !got.Custom || len(got.Branches) != 0 {
		t.Errorf("the environment is %+v, want it open to no branch", got)
	}
	if w.stateValues("github_repository_environment.approve") != nil {
		t.Error("the state holds the environment, want it not there")
	}
}

// Scenario: An existing environment is not overwritten
func TestAnExistingEnvironmentIsNotOverwritten(t *testing.T) {
	api := newEnvironmentAPI(t)
	w := newWorkDir(t, environmentConfig("approve", `["example-second"]`, `["main"]`)).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	holds(t, out, "approve", "tunnel49/tackler", "exists", "tackler/approve")
	noEnvironmentWrites(t, api)
	if got := liveEnvironment(t, api, "approve"); !reflect.DeepEqual(got, approveEnvironment()) {
		t.Errorf("the environment is %+v, want it unchanged", got)
	}
}

// Scenario: An environment taken out of the configuration stays
func TestAnEnvironmentTakenOutOfTheConfigurationStays(t *testing.T) {
	api := newEnvironmentAPI(t)
	w := importedEnvironment(t, api)
	w.write(environmentHeader)
	w.must("plan", "-input=false", "-refresh=true", "-out=out", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "out")
	if w.stateValues("github_repository_environment.approve") != nil {
		t.Error("the state still holds the environment")
	}
	if got := liveEnvironment(t, api, "approve"); !reflect.DeepEqual(got, approveEnvironment()) {
		t.Errorf("the environment is %+v, want it unchanged", got)
	}
	noEnvironmentWrites(t, api)
}

// Case: GitHub leaves can_admins_bypass out of its answer
func TestAnImportFailsWhenGitHubLeavesOutAdminsCanBypass(t *testing.T) {
	api := newEnvironmentAPI(t)
	api.SetEnvironment("tunnel49/tackler", approveEnvironment())
	api.OmitAdminsCanBypass()
	w := newWorkDir(t, environmentImport("tackler/approve")).at(api)
	w.must("init", "-input=false")
	holds(t, failedEnvironmentPlan(t, w, api), "approve", "tunnel49/tackler", "admins_can_bypass", "didn't show")
}

// Case: GitHub refuses the second of two branches after the environment is made
func TestGitHubRefusesTheSecondBranchAfterTheEnvironmentIsMade(t *testing.T) {
	api := newEnvironmentAPI(t)
	api.RefuseBranch("release/*")
	w := newWorkDir(t, environmentConfig("other", `["example-owner"]`, `["main", "release/*"]`)).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	out, code := w.tofu("apply", "-input=false", "-var=token=write-token", "tfplan")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	holds(t, out, "other", "tunnel49/tackler", "open to the configured branches main only", "Delete the environment on GitHub before the next try")
	if got := liveEnvironment(t, api, "other"); !reflect.DeepEqual(got.Branches, []string{"main"}) {
		t.Errorf("the environment is %+v, want it open to main only", got)
	}
}
