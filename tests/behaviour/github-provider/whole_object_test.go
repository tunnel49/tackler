package githubprovider_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: No write replaces a whole object
//
// newAPI checks this after every test of the spec; this test runs each kind of write the
// provider makes (a creation, an update, a rename and a deletion) and checks the same.
func TestNoWriteReplacesAWholeObject(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=create", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "create")

	w.write(strings.Replace(labelConfiguration, `color       = "0e8a16"`, `color       = "1d76db"`, 1))
	w.must("plan", "-input=false", "-refresh=true", "-out=update", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "update")

	w.write(strings.Replace(labelConfiguration, `name        = "tackler:smoke"`, `name        = "tackler:proof"`, 1))
	w.must("plan", "-input=false", "-refresh=true", "-out=rename", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "rename")

	w.must("plan", "-input=false", "-destroy", "-refresh=true", "-out=destroy", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "destroy")

	written := writes(api.Requests())
	if len(written) != 4 {
		t.Errorf("%d writes, want four (a creation, an update, a rename and a deletion): %+v", len(written), written)
	}
	if got := wholeObjectWrites(api.Requests()); len(got) != 0 {
		t.Errorf("the fake GitHub API got %+v, want no PUT and no write naming more than one label", got)
	}
}

// Scenario: Only updates GitHub has no smaller call for are a PUT to the GitHub API
// (object-writes)
//
// GitHub's one call that changes a ruleset sends it whole, rules list included, and its one call
// that changes topics sends them all, its one call that changes an environment holds its reviewers
// as a list; the check accepts both.
func TestOnlyARulesetsAndTopicsUpdatesAreAPutAcceptsThem(t *testing.T) {
	for path, body := range map[string]string{
		"/repos/tunnel49/tackler/rulesets/42":          `{"name":"main","enforcement":"active","rules":[{"type":"deletion"},{"type":"non_fast_forward"}]}`,
		"/repos/tunnel49/tackler/topics":               `{"names":["loom","factory"]}`,
		"/repos/tunnel49/tackler/environments/approve": `{"reviewers":[{"type":"User","id":5001}],"can_admins_bypass":false}`,
	} {
		put := githubapi.Request{Method: http.MethodPut, Path: path, Body: body}
		if got := wholeObjectWrites([]githubapi.Request{put}); len(got) != 0 {
			t.Errorf("the check reports %+v, want PUT %s accepted", got, path)
		}
	}
}

// Scenario: Only a ruleset's and a repository's topics' updates are a PUT to the GitHub API
// (object-writes)
//
// Every other PUT is still a write that replaces a whole object.
func TestOnlyARulesetsAndTopicsUpdatesAreAPutReportsAnyOther(t *testing.T) {
	for _, path := range []string{
		"/repos/tunnel49/tackler/rulesets",
		"/repos/tunnel49/tackler/rulesets/42/history",
		"/repos/tunnel49/tackler/topics/loom",
		"/repos/tunnel49/tackler/environments",
		"/repos/tunnel49/tackler/environments/approve/secrets/token",
		"/repos/tunnel49/tackler/environments/approve/deployment-branch-policies",
		"/repos/tunnel49/tackler/issues/1/labels",
		"/repos/tunnel49/tackler/branches/main/protection",
		"/orgs/tunnel49/rulesets/42",
	} {
		put := githubapi.Request{Method: http.MethodPut, Path: path, Body: `{}`}
		if got := wholeObjectWrites([]githubapi.Request{put}); len(got) != 1 {
			t.Errorf("the check reports %+v for PUT %s, want it reported as a write that replaces a whole object", got, path)
		}
	}
}

// Scenario: Only a ruleset's and a repository's topics' updates are a PUT to the GitHub API
// (object-writes)
//
// The options of an issue field may be written as a list in the POST that makes the field and the
// PATCH that changes it, and nothing else of them may be a list.
func TestAnIssueFieldsOptionsMayBeWrittenAsAList(t *testing.T) {
	for _, r := range []githubapi.Request{
		{Method: http.MethodPost, Path: "/orgs/tunnel49/issue-fields", Body: `{"name":"Kind","options":[{"name":"A"},{"name":"B"}]}`},
		{Method: http.MethodPatch, Path: "/orgs/tunnel49/issue-fields/51", Body: `{"options":[{"id":1,"name":"A"}]}`},
	} {
		if got := wholeObjectWrites([]githubapi.Request{r}); len(got) != 0 {
			t.Errorf("the check reports %+v, want %s %s accepted", got, r.Method, r.Path)
		}
	}
	for _, r := range []githubapi.Request{
		{Method: http.MethodPost, Path: "/orgs/tunnel49/issue-fields", Body: `{"name":"Kind","labels":["a"]}`},
		{Method: http.MethodPatch, Path: "/orgs/tunnel49/issue-fields/51", Body: `{"names":["a","b"]}`},
		{Method: http.MethodPut, Path: "/orgs/tunnel49/issue-fields/51", Body: `{"options":[]}`},
		{Method: http.MethodPatch, Path: "/orgs/tunnel49/issue-types/51", Body: `{"options":[]}`},
	} {
		if got := wholeObjectWrites([]githubapi.Request{r}); len(got) != 1 {
			t.Errorf("the check reports %+v for %s %s, want it reported", got, r.Method, r.Path)
		}
	}
}
