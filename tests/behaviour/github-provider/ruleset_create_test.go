package githubprovider_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Scenario: A missing ruleset is created
func TestAMissingRulesetIsCreated(t *testing.T) {
	api := newAPI(t)
	api.SetRuleset("tunnel49/tackler", mainRuleset)
	w := newWorkDir(t, strings.Replace(rulesetConfiguration, `= "main"`, `= "checks"`, 1)).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	if got := writes(api.Requests()); len(got) != 1 {
		t.Errorf("the fake GitHub API got the writes %+v, want one", got)
	}
	all := api.Rulesets("tunnel49/tackler")
	if len(all) != 2 || !reflect.DeepEqual(all[0], mainRuleset) {
		t.Fatalf("the repository holds the rulesets %+v, want 42 unchanged and a new one", all)
	}
	want := mainRuleset
	want.ID, want.Name, want.BypassRoles = all[1].ID, "checks", nil
	if got := all[1]; !reflect.DeepEqual(got, want) {
		t.Errorf("the new ruleset is %+v, want %+v", got, want)
	}
	if got, want := w.stateValues("github_repository_ruleset.main")["id"], fmt.Sprintf("tackler/%d", all[1].ID); got != want {
		t.Errorf("the state records the id %v, want %s", got, want)
	}
}

// Scenario: A ruleset deleted outside Tackler is created again
func TestARulesetDeletedOutsideTacklerIsCreatedAgain(t *testing.T) {
	api := newAPI(t)
	w := importedRuleset(t, api)
	api.DeleteRuleset("tunnel49/tackler", 42)
	w.write(rulesetConfiguration)
	w.must("plan", "-input=false", "-refresh=true", "-out=again", "-var=token=read-token")
	if c := w.proposed("again"); len(c) != 1 || c[0].Address != "github_repository_ruleset.main" || !slices.Equal(c[0].Change.Actions, []string{"create"}) {
		t.Errorf("the plan proposes %+v, want only github_repository_ruleset.main created", c)
	}
}

// Scenario: A ruleset taken out of the configuration is deleted
func TestARulesetTakenOutOfTheConfigurationIsDeleted(t *testing.T) {
	for _, gone := range []bool{false, true} {
		t.Run(fmt.Sprintf("already gone %t", gone), func(t *testing.T) {
			api := newAPI(t)
			w := importedRuleset(t, api)
			w.write(rulesetConfiguration[:strings.Index(rulesetConfiguration, "resource")])
			w.must("plan", "-input=false", "-refresh=true", "-out=out", "-var=token=read-token")
			if c := w.proposed("out"); len(c) != 1 || !slices.Equal(c[0].Change.Actions, []string{"delete"}) {
				t.Fatalf("the plan proposes %+v, want only the ruleset deleted", c)
			}
			if gone {
				api.DeleteRuleset("tunnel49/tackler", 42)
			}
			w.must("apply", "-input=false", "-var=token=write-token", "out")
			if all := api.Rulesets("tunnel49/tackler"); len(all) != 0 {
				t.Errorf("the repository still holds %+v", all)
			}
			if w.stateValues("github_repository_ruleset.main") != nil {
				t.Error("the state still holds the ruleset")
			}
		})
	}
}
