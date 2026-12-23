package githubprovider_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// importedRuleset is a work directory whose state holds github_repository_ruleset.main,
// imported from mainRuleset as in "A ruleset is imported with no change".
func importedRuleset(t *testing.T, api *githubapi.Server) *workDir {
	t.Helper()
	api.SetRuleset("tunnel49/tackler", mainRuleset)
	w := newWorkDir(t, rulesetImport("tackler/42")).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")
	return w
}

// Scenario: A hidden repository fails the ruleset's read
func TestAHiddenRepositoryFailsTheRulesetsRead(t *testing.T) {
	api := newAPI(t)
	w := importedRuleset(t, api)
	api.HideRepo("tunnel49/tackler")
	out, code := w.tofu("plan", "-input=false", "-refresh=true", "-var=token=read-token")
	if code == 0 {
		t.Fatalf("the plan exited 0, want a failure:\n%s", out)
	}
	out = strings.Join(strings.Fields(out), " ")
	for _, s := range []string{"tunnel49/tackler", "can't be seen"} {
		if !strings.Contains(out, s) {
			t.Errorf("the plan's message doesn't hold %q:\n%s", s, out)
		}
	}
	if w.stateValues("github_repository_ruleset.main") == nil {
		t.Error("the state no longer holds github_repository_ruleset.main, want it kept")
	}
}
