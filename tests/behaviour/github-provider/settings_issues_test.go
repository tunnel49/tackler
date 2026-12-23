package githubprovider_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// issuePolicyConfiguration is the spec's "issue policy configuration": the settings configuration
// that also lets only collaborators open issues.
var issuePolicyConfiguration = strings.Replace(settingsConfiguration, "  delete_branch_on_merge = true\n",
	"  delete_branch_on_merge = true\n  issue_creation_policy  = \"collaborators_only\"\n", 1)

// issuesFromCollaborators are the settings the issue policy configuration sets.
var issuesFromCollaborators = githubapi.RepoSettings{DeleteBranchOnMerge: true, IssueCreationPolicy: "collaborators_only"}

// onlySetTheIssuePolicy fails the test unless written is exactly one GraphQL change of
// tunnel49/tackler to issues from collaborators only, holding nothing else.
func onlySetTheIssuePolicy(t *testing.T, api *githubapi.Server, written []githubapi.Request) {
	t.Helper()
	if len(written) != 1 {
		t.Fatalf("%d writes, want exactly one: %+v", len(written), written)
	}
	var body struct {
		Variables struct {
			Input map[string]any `json:"input"`
		} `json:"variables"`
	}
	_ = json.Unmarshal([]byte(written[0].Body), &body)
	want := map[string]any{"repositoryId": api.RepositoryNodeID("tunnel49/tackler"), "issueCreationPolicy": "COLLABORATORS_ONLY"}
	if written[0].Path != "/graphql" || !reflect.DeepEqual(body.Variables.Input, want) {
		t.Errorf("the write was %s %s %s, want one GraphQL change holding %v only", written[0].Method, written[0].Path, written[0].Body, want)
	}
}

// Scenario: The issue policy is set with the other settings
func TestTheIssuePolicyIsSetWithTheOtherSettings(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, issuePolicyConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	if got := api.RepoSettings("tunnel49/tackler"); got != issuesFromCollaborators {
		t.Errorf("tunnel49/tackler has %+v, want %+v", got, issuesFromCollaborators)
	}
	written := writes(api.Requests())
	if len(written) != 2 {
		t.Fatalf("%d writes, want exactly two: %+v", len(written), written)
	}
	onlyWrote(t, written[:1], map[string]any{"delete_branch_on_merge": true})
	onlySetTheIssuePolicy(t, api, written[1:])
}

// Scenario: An issue policy changed outside Tackler is set back
func TestAnIssuePolicyChangedOutsideTacklerIsSetBack(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, issuePolicyConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	api.SetRepoSettings("tunnel49/tackler", githubapi.RepoSettings{DeleteBranchOnMerge: true, IssueCreationPolicy: "all"})
	before := len(api.Requests())
	w.must("plan", "-input=false", "-refresh=true", "-out=drift", "-var=token=read-token")
	w.updatesOnly("drift", "issue_creation_policy")
	w.must("apply", "-input=false", "-var=token=write-token", "drift")

	onlySetTheIssuePolicy(t, api, writes(api.Requests()[before:]))
	if got := api.RepoSettings("tunnel49/tackler"); got != issuesFromCollaborators {
		t.Errorf("tunnel49/tackler has %+v after the apply, want %+v again", got, issuesFromCollaborators)
	}
}

// Scenario: An issue policy added to recorded settings plans alike with and without GitHub
func TestAnIssuePolicyAddedToRecordedSettingsPlansAlikeWithAndWithoutGitHub(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	api.SetRepoSettings("tunnel49/tackler", issuesFromCollaborators)
	w.write(issuePolicyConfiguration)
	w.must("plan", "-input=false", "-refresh=false", "-out=from-state", "-var=token=none")
	w.updatesOnly("from-state", "issue_creation_policy")
	w.must("plan", "-input=false", "-refresh=true", "-out=from-github", "-var=token=read-token")
	w.updatesOnly("from-github", "issue_creation_policy")
}

// Scenario: A refused issue policy fails with GitHub's message
func TestARefusedIssuePolicyFailsWithGitHubsMessage(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	// GitHub answers a GraphQL change the token may not make with 200 and errors.
	api.FailWrites(http.StatusOK, `{"data":{"updateRepository":null},"errors":[{"type":"FORBIDDEN","message":"Resource not accessible by integration"}]}`)
	w.write(issuePolicyConfiguration)
	out, code := w.tofu("apply", "-input=false", "-auto-approve", "-var=token=write-token")
	if code == 0 {
		t.Fatalf("the apply exited 0, want a failure:\n%s", out)
	}
	said := strings.Join(strings.Fields(out), " ")
	for _, want := range []string{"permission was refused", "tunnel49/tackler", "Resource not accessible by integration"} {
		if !strings.Contains(said, want) {
			t.Errorf("the apply's output doesn't hold %q:\n%s", want, out)
		}
	}
}

// Scenario: An issue policy GitHub doesn't show is kept as recorded
func TestAnIssuePolicyGitHubDoesNotShowIsKeptAsRecorded(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, issuePolicyConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	api.HideIssuePolicy("tunnel49/tackler")
	if out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token"); code != 0 {
		t.Errorf("the plan exited %d, want 0 (no change):\n%s", code, out)
	}
}

// Scenario: An issue policy taken out of the configuration stays on GitHub
func TestAnIssuePolicyTakenOutOfTheConfigurationStaysOnGitHub(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, issuePolicyConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	w.write(settingsConfiguration)
	before := len(api.Requests())
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")
	if written := writes(api.Requests()[before:]); len(written) != 0 {
		t.Errorf("%d writes, want none: %+v", len(written), written)
	}
	if got := api.RepoSettings("tunnel49/tackler"); got != issuesFromCollaborators {
		t.Errorf("tunnel49/tackler has %+v, want it left at %+v", got, issuesFromCollaborators)
	}
}
