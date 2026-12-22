package githubprovider_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// policyConfiguration is the spec's "policy configuration": the settings configuration that also
// lets only collaborators open pull requests.
var policyConfiguration = strings.Replace(settingsConfiguration, "  delete_branch_on_merge = true\n",
	"  delete_branch_on_merge = true\n  pull_request_creation_policy = \"collaborators_only\"\n", 1)

// onlyWrote fails the test unless written is exactly one PATCH of tunnel49/tackler holding
// exactly fields.
func onlyWrote(t *testing.T, written []githubapi.Request, fields map[string]any) {
	t.Helper()
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	var got map[string]any
	_ = json.Unmarshal([]byte(written[0].Body), &got)
	if written[0].Method != http.MethodPatch || written[0].Path != "/repos/tunnel49/tackler" || !reflect.DeepEqual(got, fields) {
		t.Errorf("the write was %s %s %s, want one PATCH of /repos/tunnel49/tackler holding %v only", written[0].Method, written[0].Path, written[0].Body, fields)
	}
}

// Scenario: The policy is set with the other settings
func TestThePolicyIsSetWithTheOtherSettings(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, policyConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	want := githubapi.RepoSettings{DeleteBranchOnMerge: true, PullRequestCreationPolicy: "collaborators_only"}
	if got := api.RepoSettings("tunnel49/tackler"); got != want {
		t.Errorf("tunnel49/tackler has %+v, want %+v", got, want)
	}
	onlyWrote(t, writes(api.Requests()), map[string]any{"delete_branch_on_merge": true, "pull_request_creation_policy": "collaborators_only"})
}

// Scenario: A policy changed outside Tackler is set back
func TestAPolicyChangedOutsideTacklerIsSetBack(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, policyConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	api.SetRepoSettings("tunnel49/tackler", githubapi.RepoSettings{DeleteBranchOnMerge: true, PullRequestCreationPolicy: "all"})
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=drift", "-var=token=read-token")
	w.updatesThePolicyOnly("drift")
	w.must("apply", "-input=false", "-var=token=write-token", "drift")

	onlyWrote(t, writes(api.Requests()[before:]), map[string]any{"pull_request_creation_policy": "collaborators_only"})
	if got := api.RepoSettings("tunnel49/tackler").PullRequestCreationPolicy; got != "collaborators_only" {
		t.Errorf("the policy is %q after the apply, want collaborators_only again", got)
	}
}

// updatesThePolicyOnly fails the test unless the saved plan's one proposed change updates
// github_repository_settings.tackler in place, setting only its policy, to collaborators_only.
func (w *workDir) updatesThePolicyOnly(plan string) {
	w.t.Helper()
	proposed := w.proposed(plan)
	if len(proposed) != 1 || proposed[0].Address != "github_repository_settings.tackler" || !slices.Equal(proposed[0].Change.Actions, []string{"update"}) {
		w.t.Fatalf("the plan %s proposes %+v, want one in-place update of github_repository_settings.tackler", plan, proposed)
	}
	if got := proposed[0].changed(); !slices.Equal(got, []string{"pull_request_creation_policy"}) {
		w.t.Errorf("the plan %s changes %v, want pull_request_creation_policy only", plan, got)
	}
	if got := proposed[0].Change.After["pull_request_creation_policy"]; got != "collaborators_only" {
		w.t.Errorf("the plan %s sets the policy to %v, want collaborators_only", plan, got)
	}
}

// Scenario: A policy added to recorded settings plans alike with and without GitHub
func TestAPolicyAddedToRecordedSettingsPlansAlikeWithAndWithoutGitHub(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	api.SetRepoSettings("tunnel49/tackler", githubapi.RepoSettings{DeleteBranchOnMerge: true, PullRequestCreationPolicy: "collaborators_only"})
	w.write(policyConfiguration)
	w.must("plan", "-input=false", "-refresh=false", "-out=from-state", "-var=token=none")
	w.updatesThePolicyOnly("from-state")
	w.must("plan", "-input=false", "-refresh=true", "-out=from-github", "-var=token=read-token")
	w.updatesThePolicyOnly("from-github")

	w.must("apply", "-input=false", "-var=token=write-token", "from-github")
	if out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token"); code != 0 {
		t.Errorf("the plan after the apply exited %d, want 0 (no change):\n%s", code, out)
	}
}

// Scenario: A policy that isn't configured is left alone
func TestAPolicyThatIsNotConfiguredIsLeftAlone(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	api.SetRepoSettings("tunnel49/tackler", githubapi.RepoSettings{DeleteBranchOnMerge: true, PullRequestCreationPolicy: "collaborators_only"})
	if out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token"); code != 0 {
		t.Errorf("the plan exited %d, want 0 (no change):\n%s", code, out)
	}
}

// Scenario: A policy taken out of the configuration stays on GitHub
func TestAPolicyTakenOutOfTheConfigurationStaysOnGitHub(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, policyConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	w.write(settingsConfiguration)
	before := len(api.Requests())
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if got := api.RepoSettings("tunnel49/tackler").PullRequestCreationPolicy; got != "collaborators_only" {
		t.Errorf("the policy is %q, want it left at collaborators_only", got)
	}
}

// Scenario: An imported repository's policy is set by the apply
func TestAnImportedRepositorysPolicyIsSetByTheApply(t *testing.T) {
	api := settingsAPI(t)
	api.SetRepoSettings("tunnel49/tackler", settingsOn)
	_, block, _ := strings.Cut(settingsImport, "import {")
	w := newWorkDir(t, policyConfiguration+"\nimport {"+block).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.updatesThePolicyOnly("tfplan")
	if imp := w.proposed("tfplan")[0].Change.Importing; imp == nil || imp.ID != "tackler" {
		t.Errorf("the plan imports %+v, want tackler", imp)
	}

	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	onlyWrote(t, writes(api.Requests()), map[string]any{"pull_request_creation_policy": "collaborators_only"})
}
