package githubprovider_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: Matching repository settings are left as they are
func TestMatchingRepositorySettingsAreLeftAsTheyAre(t *testing.T) {
	api := settingsAPI(t)
	w := newWorkDir(t, settingsConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	before := len(api.Requests())
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token")
	if code != 0 {
		t.Errorf("the plan reading the live objects exited %d, want 0 (no change):\n%s", code, out)
	}
	during := api.Requests()[before:]
	read := func(r githubapi.Request) bool {
		return r.Method == http.MethodGet && r.Path == "/repos/tunnel49/tackler"
	}
	if !slices.ContainsFunc(during, read) {
		t.Errorf("the plan didn't read tunnel49/tackler from GitHub, want a GET of the repository: %+v", during)
	}
	if written := writes(during); len(written) != 0 {
		t.Errorf("%d writes after the apply, want none: %+v", len(written), written)
	}
}
