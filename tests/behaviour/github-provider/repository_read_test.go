package githubprovider_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// appliedRepository applies configuration to repositoryAPI's fake and returns both.
func appliedRepository(t *testing.T, configuration string) (*githubapi.Server, *workDir) {
	t.Helper()
	api := repositoryAPI(t)
	w := newWorkDir(t, configuration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	return api, w
}

// Scenario: A matching repository is left as it is
func TestAMatchingRepositoryIsLeftAsItIs(t *testing.T) {
	api, w := appliedRepository(t, repositoryConfiguration)
	before := len(api.Requests())
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-detailed-exitcode", "-var=token=read-token")
	if code != 0 {
		t.Errorf("the plan reading the live objects exited %d, want 0 (no change):\n%s", code, out)
	}
	during := api.Requests()[before:]
	if !slices.ContainsFunc(during, func(r githubapi.Request) bool {
		return r.Method == http.MethodGet && r.Path == "/repos/tunnel49/weft"
	}) {
		t.Errorf("the plan didn't read tunnel49/weft; requests: %+v", during)
	}
	if got := writes(during); len(got) != 0 {
		t.Errorf("the fake GitHub API got the writes %+v, want none", got)
	}
}
