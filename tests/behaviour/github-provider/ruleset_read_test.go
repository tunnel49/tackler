package githubprovider_test

import (
	"reflect"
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

// Scenario: A planned change to a ruleset is refused
func TestAPlannedChangeToARulesetIsRefused(t *testing.T) {
	check := func(t *testing.T, w *workDir, api *githubapi.Server) {
		t.Helper()
		out, code := w.tofu("plan", "-input=false", "-refresh=true", "-out=change", "-var=token=read-token")
		if code == 0 {
			t.Fatalf("the plan exited 0, want a failure:\n%s", out)
		}
		out = strings.Join(strings.Fields(out), " ")
		for _, s := range []string{"github_repository_ruleset.main", "aren't changed yet"} {
			if !strings.Contains(out, s) {
				t.Errorf("the plan's message doesn't hold %q:\n%s", s, out)
			}
		}
		if got := writes(api.Requests()); len(got) != 0 {
			t.Errorf("the fake GitHub API got the writes %+v, want none", got)
		}
		if got, _ := api.Ruleset("tunnel49/tackler", 42); !reflect.DeepEqual(got, mainRuleset) {
			t.Errorf("the ruleset is %+v, want it unchanged: %+v", got, mainRuleset)
		}
	}
	t.Run("an update", func(t *testing.T) {
		api := newAPI(t)
		w := importedRuleset(t, api)
		w.write(strings.Replace(rulesetImport("tackler/42"), `enforcement      = "active"`, `enforcement      = "evaluate"`, 1))
		check(t, w, api)
	})
	t.Run("a creation", func(t *testing.T) {
		api := newAPI(t)
		api.SetRuleset("tunnel49/tackler", mainRuleset)
		w := newWorkDir(t, rulesetConfiguration).at(api)
		w.must("init", "-input=false")
		check(t, w, api)
	})
	t.Run("a deletion", func(t *testing.T) {
		api := newAPI(t)
		w := importedRuleset(t, api)
		// The configuration without the ruleset: the plan would delete it.
		w.write(rulesetConfiguration[:strings.Index(rulesetConfiguration, "resource")])
		check(t, w, api)
	})
}
