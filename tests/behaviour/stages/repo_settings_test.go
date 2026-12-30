// Behaviour tests for stage 2's repository settings, one per scenario of the
// github-repo-settings spec (openspec/specs/github-repo-settings/spec.md), run as
// labels_test.go runs the labels' scenarios.
package stages_test

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// listedSettings are the addresses of the repository settings config/github/repos.yaml lists.
var listedSettings = map[string]bool{
	`module.repos.github_repository_settings.this["tackler"]`:  true,
	`module.repos.github_repository_settings.this["loom"]`:     true,
	`module.repos.github_repository_settings.this["loom-e2e"]`: true,
	`module.repos.github_repository_settings.this["temple"]`:   true,
	`module.repos.github_repository_settings.this["weave"]`:    true,
	`module.repos.github_repository_settings.this["starling"]`: true,
	`module.repos.github_repository_settings.this["dialekt"]`:  true,
	`module.repos.github_repository_settings.this["samples"]`:  true,
}

// createdRepositories are the addresses of the repositories config/github/repos.yaml lists with create.
var createdRepositories = map[string]bool{
	`module.repos.github_repository.this["weave"]`:    true,
	`module.repos.github_repository.this["starling"]`: true,
	`module.repos.github_repository.this["dialekt"]`:  true,
	`module.repos.github_repository.this["samples"]`:  true,
}

// Requirement: Stage 2 plans the configured repository settings

// Scenario: Every repository deletes merged branches
func TestEveryRepositoryDeletesMergedBranches(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Every repository deletes merged branches",
		stage: "2-github",
		file:  "every-repo-deletes-merged-branches.tftest.hcl",
	})
}

// Scenario: Every repository takes pull requests from collaborators only
func TestEveryRepositoryTakesPullRequestsFromCollaboratorsOnly(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Every repository takes pull requests from collaborators only",
		stage: "2-github",
		file:  "every-repo-collaborators-only.tftest.hcl",
	})
}

// Scenario: Each configured repository's settings are planned
func TestEachConfiguredRepositorysSettingsArePlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Each configured repository's settings are planned",
		stage: "2-github",
		file:  "configured-repos.tftest.hcl",
		repos: "tackler-and-loom.repos.yaml",
	})
}

// Requirement: Merge commits take the pull request's title and description

// Scenario: Every repository's merge commits take the pull request's title and description
func TestEveryRepositorysMergeCommitsTakeThePullRequestsTitleAndDescription(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Every repository's merge commits take the pull request's title and description",
		stage: "2-github",
		file:  "every-repo-merge-commits.tftest.hcl",
	})
}

// Requirement: A changed setting is corrected in place

// Scenario: A turned-off setting updates in place
// (As "A new colour updates the label in place": the helper module set-repos/ writes the stage
// copy's repos.yaml between the apply and the plan, and the plan is read as `tofu test
// -verbose` prints it.)
func TestATurnedOffSettingUpdatesInPlace(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "A turned-off setting updates in place",
		stage:   "2-github",
		file:    "setting-turned-off.tftest.hcl",
		repos:   "tackler-and-loom.repos.yaml",
		planRun: "plan_with_tackler_turned_off",
		want: []string{
			`# module.repos.github_repository_settings.this["tackler"] will be updated in-place
			~ resource "github_repository_settings" "this" {
			    ~ delete_branch_on_merge = true -> false
			      id                     = "1"
			      # (1 unchanged attribute hidden)
			  }`,
			"Plan: 0 to add, 1 to change, 0 to destroy.",
		},
	})
}

// Requirement: A repository taken out of the configuration is left as it is

// Scenario: A repository taken out is destroyed in the plan, the others kept
func TestARepositoryTakenOutIsDestroyedInThePlanTheOthersKept(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "A repository taken out is destroyed in the plan, the others kept",
		stage:   "2-github",
		file:    "repo-taken-out.tftest.hcl",
		repos:   "tackler-and-loom.repos.yaml",
		planRun: "plan_without_loom",
		want: []string{
			`# module.repos.github_repository_settings.this["loom"] will be destroyed`,
			"Plan: 0 to add, 0 to change, 1 to destroy.",
		},
	})
}

// Scenario: A repository taken out is left untouched on GitHub
// (On a liveStage, plain tofu with Tackler's provider and the fake GitHub API, as the labels'
// rename: the applies target module.repos, since Google isn't stood in for beyond the handed-on
// object.)
func TestARepositoryTakenOutIsLeftUntouchedOnGitHub(t *testing.T) {
	t.Parallel()
	api := githubapi.New(t)
	api.SetRepoSettings("tunnel49/tackler", githubapi.RepoSettings{})
	api.SetRepoSettings("tunnel49/loom", githubapi.RepoSettings{DeleteBranchOnMerge: true})
	api.SetRepo("tunnel49/loom-e2e") // the rulesets of the repositories from here on are in the module too
	api.SetRepo("tunnel49/temple")
	api.SetRepo("tunnel49/dialekt")
	api.SetRepo("tunnel49/weave")
	api.SetRepo("tunnel49/starling")
	api.SetRepo("tunnel49/samples")
	s := newLiveStage(t, "2-github", api, "")
	testInputs := append([]string{"-input=false", "-auto-approve", "-target=module.repos"}, stage2Inputs...)

	// Applied with the test repositories.
	s.plant("2-github", "tackler-and-loom.repos.yaml", "config/github/repos.yaml")
	s.must(append([]string{"apply"}, testInputs...)...)
	if !api.RepoSettings("tunnel49/tackler").DeleteBranchOnMerge || api.RepoSettings("tunnel49/loom").DeleteBranchOnMerge {
		t.Fatalf("after the first apply tackler %+v, loom %+v: want tackler on and loom off", api.RepoSettings("tunnel49/tackler"), api.RepoSettings("tunnel49/loom"))
	}

	// Applied again with loom taken out.
	s.plant("2-github", "tackler-only.repos.yaml", "config/github/repos.yaml")
	before := len(api.Requests())
	s.must(append([]string{"apply"}, testInputs...)...)

	for _, r := range api.Requests()[before:] {
		if r.Method != http.MethodGet {
			t.Errorf("the second apply sent %s %s %s, want no write", r.Method, r.Path, r.Body)
		}
	}
	if api.RepoSettings("tunnel49/loom").DeleteBranchOnMerge {
		t.Error("tunnel49/loom has delete_branch_on_merge on, want it kept as it was (off)")
	}
	if state := s.must("state", "list"); strings.Contains(state, `github_repository_settings.this["loom"]`) {
		t.Errorf("the state still holds loom's settings:\n%s", state)
	}
}

// Requirement: Stage 2 plans repository settings without GitHub

// Scenario: Repository settings are planned with no request to GitHub
// (As "Stage 2 is planned with Tackler's provider and no network", on a liveStage with the
// fake, which serves no repository: any request would be recorded.)
func TestRepositorySettingsArePlannedWithNoRequestToGitHub(t *testing.T) {
	t.Parallel()
	api := githubapi.New(t)
	s := newLiveStage(t, "2-github", api, "")
	s.must(append([]string{"plan", "-refresh=false", "-input=false", "-out=plan"}, stage2Inputs...)...)

	created := map[string]any{}
	for _, c := range s.changes("plan") {
		if listedSettings[c.Address] && slices.Equal(c.Change.Actions, []string{"create"}) {
			created[c.Change.After["repository"].(string)] = c.Change.After["delete_branch_on_merge"]
		}
	}
	if want := map[string]any{"tackler": true, "loom": true, "loom-e2e": true, "temple": true, "weave": true, "starling": true, "dialekt": true, "samples": true}; !reflect.DeepEqual(created, want) {
		t.Errorf("the plan creates repository settings %v, want %v", created, want)
	}
	if reqs := api.Requests(); len(reqs) != 0 {
		t.Errorf("the fake GitHub API received %d requests, want none: %+v", len(reqs), reqs)
	}
}

// Scenario: Every repository has no wiki and every merge method, and all but tackler have auto-merge
func TestEveryRepositoryHasNoWikiAndEveryMergeMethodAndAllButTacklerHaveAutoMerge(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Every repository has no wiki and every merge method, and all but tackler have auto-merge",
		stage: "2-github",
		file:  "every-repo-on-off-settings.tftest.hcl",
	})
}

// Scenario: Every repository takes issues from collaborators only
func TestEveryRepositoryTakesIssuesFromCollaboratorsOnly(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Every repository takes issues from collaborators only",
		stage: "2-github",
		file:  "every-repo-issues-from-collaborators.tftest.hcl",
	})
}

// Scenario: Only Loom's repositories have the topic loom
func TestOnlyLoomsRepositoriesHaveTheTopicLoom(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Only Loom's repositories have the topic loom",
		stage: "2-github",
		file:  "loom-repos-have-the-topic.tftest.hcl",
	})
}
