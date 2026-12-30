// Behaviour tests for the rulesets stage 2 manages, one per scenario of the github-rulesets spec
// (openspec/specs/github-rulesets/spec.md), run as labels_test.go runs the labels' scenarios.
package stages_test

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// rulesetAddresses is what the address in stage 2 of every ruleset starts with.
const rulesetAddresses = `module.repos.github_repository_ruleset.this["`

// Requirement: Stage 2 manages the rulesets in its configuration

// Scenario: The repositories' rulesets are configured
func TestTheRepositoriesRulesetsAreConfigured(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The repositories' rulesets are configured",
		stage: "2-github",
		file:  "rulesets-configured.tftest.hcl",
	})
}

// Requirement: Live rulesets are imported and set to their configuration

// liveRuleset is a ruleset as loom's repo-setup left it on GitHub, with stage 2's address for it.
type liveRuleset struct {
	address, repo string
	ruleset       githubapi.Ruleset
}

// liveRulesets are the rulesets stage 2 takes over, read from GitHub on 2026-12-23.
func liveRulesets() []liveRuleset {
	const actions, audit = 15368, 6158538
	var live []liveRuleset
	add := func(repo string, r githubapi.Ruleset) {
		r.Target, r.Enforcement, r.BypassRoles = "branch", "active", []int64{2, 5}
		address := rulesetAddresses + repo + "/" + r.Name + `"]`
		live = append(live, liveRuleset{address, "tunnel49/" + repo, r})
	}
	loomMain := func(id int64, checks map[string]int64) githubapi.Ruleset {
		return githubapi.Ruleset{
			ID: id, Name: "loom-main", Include: []string{"~DEFAULT_BRANCH"}, Checks: checks,
			Rules: []string{"deletion", "non_fast_forward", "pull_request", "required_linear_history"},
		}
	}
	backup := func(id int64) githubapi.Ruleset {
		return githubapi.Ruleset{
			ID: id, Name: "backup", Include: []string{"refs/heads/backup/*"}, Rules: []string{"deletion", "update"},
		}
	}
	add("loom-e2e", loomMain(29102460, map[string]int64{"ci": actions, "pr-title / pr-title": actions}))
	add("loom", loomMain(29102370, map[string]int64{"ci": actions, "pr-title": actions, "audit": audit}))
	add("loom", backup(29148555))
	add("temple", loomMain(29215024, map[string]int64{"ci": actions, "pr-title / pr-title": actions, "audit": audit}))
	add("temple", backup(29215025))
	return live
}

// configuredChecks are the required checks the configuration leaves r: all it had but audit, which
// no repository requires (tackler#381).
func configuredChecks(r githubapi.Ruleset) map[string]int64 {
	checks := maps.Clone(r.Checks)
	delete(checks, "audit")
	return checks
}

// configuredQueue is the merge queue the configuration gives the ruleset at address: each loom-main has the same.
func configuredQueue(address string) *githubapi.MergeQueue {
	if !strings.HasSuffix(address, `/loom-main"]`) {
		return nil
	}
	return &githubapi.MergeQueue{MergeMethod: "SQUASH", GroupingStrategy: "ALLGREEN", MaxToBuild: 5, MaxToMerge: 5,
		MinToMerge: 1, MinWaitMinutes: 0, TimeoutMinutes: 30}
}

// Scenario: The live rulesets are imported and left with their configuration
// (As "The Weave project is imported without a write", with the repository's own maintenance.tf.)
func TestTheLiveRulesetsAreImportedAndLeftWithTheirConfiguration(t *testing.T) {
	t.Parallel()
	descs, problems, err := importdesc.Read(root, "tofu/2-github")
	if err != nil || len(problems) > 0 {
		t.Fatalf("stage 2's descriptions: %v %v", err, problems)
	}
	api := githubapi.New(t)
	for _, name := range []string{"tackler", "loom", "loom-e2e", "temple"} {
		api.SetRepo("tunnel49/" + name)
	}
	described, ids := liveEnvironments(t, api), map[string]string{} // maintenance.tf imports them too
	for address, d := range described {
		ids[address] = d.ID
	}
	for _, live := range liveRulesets() {
		i := slices.IndexFunc(descs, func(d importdesc.Description) bool { return d.To == live.address })
		if i < 0 {
			t.Fatalf("tofu/2-github/imports/ holds no description of %s", live.address)
		}
		described[live.address], ids[live.address] = descs[i], descs[i].ID
		api.SetRuleset(live.repo, live.ruleset)
	}
	sealed, _ := seededPlan(t, "module.repos", []string{"-target=module.repos"}, described)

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

	changes := moduleChanges(s, "module.repos", "plan")
	for _, live := range liveRulesets() {
		c := changes[live.address].Change
		actions, rules := []string{"update"}, []any{}
		if live.ruleset.Name == "backup" {
			actions, rules = []string{"no-op"}, []any{"deletion", "update"}
		}
		if len(c.Importing) == 0 || !slices.Equal(c.Actions, actions) {
			t.Errorf("the plan proposes %v for %s, importing %s, want an import with %v", c.Actions, live.address, c.Importing, actions)
		}
		for name, after := range c.After {
			queued := name == "merge_queue" && configuredQueue(live.address) != nil
			if name != "rules" && name != "required_checks" && !queued && !reflect.DeepEqual(c.Before[name], after) {
				t.Errorf("the plan changes %s of %s from %v to %v, want only rules, required_checks and a loom-main's merge_queue changed", name, live.address, c.Before[name], after)
			}
		}
		checks := map[string]any{}
		for name, app := range configuredChecks(live.ruleset) {
			checks[name] = float64(app)
		}
		if got, _ := c.After["required_checks"].(map[string]any); !maps.Equal(got, checks) {
			t.Errorf("the plan leaves %s the required checks %v, want %v", live.address, got, checks)
		}
		if got := c.After["rules"]; !reflect.DeepEqual(got, rules) {
			t.Errorf("the plan leaves %s the rules %v, want %v", live.address, got, rules)
		}
	}
	if differ, err := stage.LiveDifferences(fresh, slices.Collect(maps.Values(described))); err != nil || len(differ) != 0 {
		t.Errorf("the imported objects differ from their descriptions: %+v (%v)", differ, err)
	}
	if differ, err := stage.CompareImporting(sealed, fresh, ids); err != nil || len(differ) != 0 {
		t.Errorf("the plan differs from the sealed one: %+v (%v)", differ, err)
	}

	// The saved plan holds every input but the ephemeral tokens.
	s.must("apply", "-input=false", "-var=token_labels=none", "-var=token_repos=none", "-var=token_planning=none", "plan")
	for _, live := range liveRulesets() {
		want := live.ruleset
		want.Checks, want.MergeQueue = configuredChecks(want), configuredQueue(live.address)
		if want.Name == "loom-main" {
			want.Rules = nil
		}
		if got, _ := api.Ruleset(live.repo, want.ID); !reflect.DeepEqual(got, want) {
			t.Errorf("%s is %+v, want %+v", live.address, got, want)
		}
	}
}
