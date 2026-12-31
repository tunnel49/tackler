// Behaviour tests for the repositories stage 2 creates, one per scenario of that requirement in
// the github-repo-settings spec (openspec/specs/github-repo-settings/spec.md), run as
// labels_test.go runs the labels' scenarios.
package stages_test

import (
	"net/http"
	"slices"
	"strings"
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

// Scenario: The repositories weave, starling, dialekt and samples are created public, with a README only
func TestTheRepositoriesWeaveStarlingAndDialektAreCreatedPublicWithAReadmeOnly(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The repositories weave, starling, dialekt and samples are created public, with a README only",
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
	api.SetRepo("tunnel49/loom") // its environments are in the module too, with their reviewer
	api.SetUsers("noclearreaction")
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

// Scenario: A repository is renamed with its note, not created again
// (On a liveStage, as "A new repository gets its settings and rulesets in the same apply": the note
// can't be in the code from the first run.)
func TestARepositoryIsRenamedWithItsNoteNotCreatedAgain(t *testing.T) {
	t.Parallel()
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")
	api.SetRepo("tunnel49/loom") // its environments are in the module too, with their reviewer
	api.SetUsers("noclearreaction")
	api.SetRepository("tunnel49/loom-template", githubapi.Repository{IsTemplate: true})
	s := newLiveStage(t, "2-github", api, "")
	s.plant("2-github", "tackler-and-new.repos.yaml", "config/github/repos.yaml")
	s.plant("2-github", "heddle.rulesets.yaml", "config/github/rulesets.yaml")
	inputs := append([]string{"-input=false", "-target=module.repos"}, stage2Inputs...)
	s.must(append([]string{"apply", "-auto-approve"}, inputs...)...)

	s.plant("2-github", "tackler-and-renamed.repos.yaml", "config/github/repos.yaml")
	s.plant("2-github", "rename-shuttle-to-bobbin.moved.tf", "tofu/2-github/maintenance.tf")
	s.must(append([]string{"plan", "-out=rename"}, inputs...)...)

	const repo = `module.repos.github_repository.this["bobbin"]`
	found := false
	for _, c := range s.changes("rename") {
		if !strings.Contains(c.Address, ".github_repository.this") {
			continue
		}
		switch {
		case c.Address == repo:
			found = true
			if c.PreviousAddress != `module.repos.github_repository.this["shuttle"]` || !slices.Equal(c.Change.Actions, []string{"update"}) {
				t.Errorf("the plan proposes %v for %s (previous address %q), want an update in place of shuttle", c.Change.Actions, c.Address, c.PreviousAddress)
			}
		case !slices.Equal(c.Change.Actions, []string{"no-op"}):
			t.Errorf("the plan proposes %v for %s, want no change", c.Change.Actions, c.Address)
		}
	}
	if !found {
		t.Fatalf("the plan has no change for %s", repo)
	}

	before := len(api.Requests())
	s.must(append([]string{"apply", "-auto-approve"}, inputs...)...)
	for _, r := range api.Requests()[before:] {
		if r.Method == http.MethodDelete || r.Method == http.MethodPost && r.Path != "/graphql" {
			t.Errorf("the rename sent %s %s, want nothing created or deleted", r.Method, r.Path)
		}
	}
	if _, ok := api.Repository("tunnel49/shuttle"); ok {
		t.Error("tunnel49/shuttle still exists, want it renamed")
	}
	if got, ok := api.Repository("tunnel49/bobbin"); !ok || got.Visibility != "private" || !api.RepoSettings("tunnel49/bobbin").DeleteBranchOnMerge {
		t.Errorf("tunnel49/bobbin is %+v (exists: %t) with the settings %+v, want shuttle with its settings", got, ok, api.RepoSettings("tunnel49/bobbin"))
	}
}
