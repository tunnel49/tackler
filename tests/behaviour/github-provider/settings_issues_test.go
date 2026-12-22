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
