// Behaviour tests for the rulesets stage 2 manages, one per scenario of the github-rulesets spec
// (openspec/specs/github-rulesets/spec.md), run as labels_test.go runs the labels' scenarios.
package stages_test

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// loomE2ERuleset is the address in stage 2 of loom-e2e's ruleset.
const loomE2ERuleset = `module.repos.github_repository_ruleset.this["loom-e2e/loom-main"]`

// Requirement: Stage 2 manages the configured rulesets

// Scenario: Only loom-e2e's ruleset is configured
func TestOnlyLoomE2EsRulesetIsConfigured(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Only loom-e2e's ruleset is configured",
		stage: "2-github",
		file:  "loom-e2e-ruleset-configured.tftest.hcl",
	})
}

// Requirement: The live rulesets are taken over

// Scenario: loom-e2e's ruleset is imported and left with its required checks
// (As "The Weave project is imported without a write", with the repository's own maintenance.tf.)
func TestLoomE2EsRulesetIsImportedAndLeftWithItsRequiredChecks(t *testing.T) {
	t.Parallel()
	descs, problems, err := importdesc.Read(root, "tofu/2-github")
	if err != nil || len(problems) > 0 {
		t.Fatalf("stage 2's descriptions: %v %v", err, problems)
	}
	i := slices.IndexFunc(descs, func(d importdesc.Description) bool { return d.To == loomE2ERuleset })
	if i < 0 {
		t.Fatalf("tofu/2-github/imports/ holds no description of %s", loomE2ERuleset)
	}
	described := descs[i]
	sealed, _ := seededPlan(t, "module.repos", map[string]importdesc.Description{loomE2ERuleset: described})

	const repo, id = "tunnel49/loom-e2e", 29102460
	api := githubapi.New(t)
	for _, name := range []string{"tackler", "loom", "temple"} {
		api.SetRepo("tunnel49/" + name)
	}
	live := githubapi.Ruleset{
		ID: id, Name: "loom-main", Target: "branch", Enforcement: "active", Include: []string{"~DEFAULT_BRANCH"},
		Rules:  []string{"deletion", "non_fast_forward", "pull_request", "required_linear_history"},
		Checks: map[string]int64{"ci": 15368, "pr-title / pr-title": 15368}, BypassRoles: []int64{2, 5},
	}
	api.SetRuleset(repo, live)

	s := newLiveStage(t, "2-github", api, "")
	maintenance, err := os.ReadFile(filepath.Join(root, "tofu", "2-github", "maintenance.tf"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.dir, "maintenance.tf"), maintenance, 0o644); err != nil {
		t.Fatal(err)
	}
	s.must(append([]string{"plan", "-input=false", "-target=module.repos", "-out=plan"}, stage2Inputs...)...)
	fresh := []byte(s.must("show", "-json", "plan"))

	c := moduleChanges(s, "module.repos", "plan")[loomE2ERuleset].Change
	if len(c.Importing) == 0 || !slices.Equal(c.Actions, []string{"update"}) {
		t.Errorf("the plan proposes %v for the ruleset, importing %s, want an import with an update", c.Actions, c.Importing)
	}
	for name, after := range c.After {
		if name != "rules" && !reflect.DeepEqual(c.Before[name], after) {
			t.Errorf("the plan changes %s from %v to %v, want only rules changed", name, c.Before[name], after)
		}
	}
	if got := c.After["rules"]; !reflect.DeepEqual(got, []any{}) {
		t.Errorf("the plan leaves the rules %v, want none", got)
	}
	if differ, err := stage.LiveDifferences(fresh, []importdesc.Description{described}); err != nil || len(differ) != 0 {
		t.Errorf("the imported ruleset differs from its description: %+v (%v)", differ, err)
	}
	if differ, err := stage.CompareImporting(sealed, fresh, map[string]string{loomE2ERuleset: described.ID}); err != nil || len(differ) != 0 {
		t.Errorf("the plan differs from the sealed one: %+v (%v)", differ, err)
	}

	// The saved plan holds every input but the ephemeral tokens.
	s.must("apply", "-input=false", "-var=token_labels=none", "-var=token_repos=none", "-var=token_planning=none", "plan")
	live.Rules = nil
	if got, _ := api.Ruleset(repo, id); !reflect.DeepEqual(got, live) {
		t.Errorf("the ruleset is %+v, want %+v", got, live)
	}
}
