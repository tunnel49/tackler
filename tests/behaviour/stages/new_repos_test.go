// Behaviour tests for the repositories stage 2 creates, one per scenario of that requirement in
// the github-repo-settings spec (openspec/specs/github-repo-settings/spec.md), run as
// labels_test.go runs the labels' scenarios.
package stages_test

import (
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Requirement: Stage 2 creates the repositories configured to be created

// Scenario: Only the repositories with create are planned to be created
func TestOnlyTheRepositoriesWithCreateArePlannedToBeCreated(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Only the repositories with create are planned to be created",
		stage: "2-github",
		file:  "new-repos.tftest.hcl",
		repos: "tackler-and-new.repos.yaml",
	})
}

// Scenario: The repositories weave and recordings are created public, with a README only
func TestTheRepositoriesWeaveAndRecordingsAreCreatedPublicWithAReadmeOnly(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The repositories weave and recordings are created public, with a README only",
		stage: "2-github",
		file:  "listed-repos-are-created.tftest.hcl",
	})
}

// Scenario: A new repository gets its settings and rulesets in the same apply
// (On a liveStage, as "A repository taken out is left untouched on GitHub".)
func TestANewRepositoryGetsItsSettingsAndRulesetsInTheSameApply(t *testing.T) {
	t.Parallel()
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")
	api.SetRepository("tunnel49/loom-template", githubapi.Repository{IsTemplate: true})
	s := newLiveStage(t, "2-github", api, "")
	s.plant("2-github", "tackler-and-new.repos.yaml", "config/github/repos.yaml")
	s.plant("2-github", "heddle.rulesets.yaml", "config/github/rulesets.yaml")
	s.must(append([]string{"apply", "-input=false", "-auto-approve", "-target=module.repos"}, stage2Inputs...)...)

	for repo, want := range map[string]githubapi.Repository{
		"tunnel49/heddle":  {Visibility: "public", GeneratedFrom: "tunnel49/loom-template"},
		"tunnel49/shuttle": {Visibility: "private", Readme: true},
	} {
		if got, ok := api.Repository(repo); !ok || got != want {
			t.Errorf("%s is %+v (exists: %t), want %+v", repo, got, ok, want)
		}
		if !api.RepoSettings(repo).DeleteBranchOnMerge {
			t.Errorf("%s doesn't delete merged branches, want its settings set", repo)
		}
	}
	if got := api.Rulesets("tunnel49/heddle"); len(got) != 1 || got[0].Name != "loom-main" {
		t.Errorf("tunnel49/heddle has the rulesets %+v, want loom-main only", got)
	}
}
