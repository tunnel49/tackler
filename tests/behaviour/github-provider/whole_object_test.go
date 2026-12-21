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

// Scenario: Only one ruleset's update is a PUT to the GitHub API (object-writes)
//
// GitHub's one call that changes a ruleset sends it whole, rules list included; the check
// accepts that update of one ruleset by its ID.
func TestOnlyOneRulesetsUpdateIsAPutAcceptsTheUpdate(t *testing.T) {
	update := githubapi.Request{
		Method: http.MethodPut,
		Path:   "/repos/tunnel49/tackler/rulesets/42",
		Body:   `{"name":"main","enforcement":"active","rules":[{"type":"deletion"},{"type":"non_fast_forward"}]}`,
	}
	if got := wholeObjectWrites([]githubapi.Request{update}); len(got) != 0 {
		t.Errorf("the check reports %+v, want the update of one ruleset by its ID accepted", got)
	}
}

// Scenario: Only one ruleset's update is a PUT to the GitHub API (object-writes)
//
// Every other PUT is still a write that replaces a whole object.
func TestOnlyOneRulesetsUpdateIsAPutReportsAnyOther(t *testing.T) {
	for _, path := range []string{
		"/repos/tunnel49/tackler/rulesets",
		"/repos/tunnel49/tackler/rulesets/42/history",
		"/repos/tunnel49/tackler/topics",
		"/repos/tunnel49/tackler/branches/main/protection",
		"/orgs/tunnel49/rulesets/42",
	} {
		put := githubapi.Request{Method: http.MethodPut, Path: path, Body: `{}`}
		if got := wholeObjectWrites([]githubapi.Request{put}); len(got) != 1 {
			t.Errorf("the check reports %+v for PUT %s, want it reported as a write that replaces a whole object", got, path)
		}
	}
}
