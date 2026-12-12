package githubprovider_test

import (
	"strings"
	"testing"
)

// Scenario: An empty token stops before any request
func TestAnEmptyTokenStopsBeforeAnyRequest(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	// The label is in the state, so a plan reading the live objects would ask GitHub for it.
	w.must("apply", "-input=false", "-auto-approve", "-var=token=write-token")

	before := len(api.Requests())
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=")
	if code == 0 {
		t.Errorf("the plan with an empty token exited 0, want a failure:\n%s", out)
	}
	if lower := strings.ToLower(out); !strings.Contains(lower, "token") || !strings.Contains(lower, "empty") {
		t.Errorf("the plan's output doesn't say the token is empty:\n%s", out)
	}
	if during := api.Requests()[before:]; len(during) != 0 {
		t.Errorf("the fake GitHub API received %d requests during the plan, want none: %+v", len(during), during)
	}
}
