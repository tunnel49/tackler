// Behaviour tests for stage 2's repository settings, one per scenario of the
// github-repo-settings spec (openspec/specs/github-repo-settings/spec.md), run as
// labels_test.go runs the labels' scenarios.
package stages_test

import "testing"

// listedSettings are the addresses of the repository settings config/github/repos.yaml lists.
var listedSettings = map[string]bool{
	`module.repos.github_repository_settings.this["tackler"]`: true,
	`module.repos.github_repository_settings.this["loom"]`:    true,
	`module.repos.github_repository_settings.this["temple"]`:  true,
}

// Requirement: Stage 2 plans the configured repository settings

// Scenario: Every repository deletes merged branches
func TestEveryRepositoryDeletesMergedBranches(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Every repository deletes merged branches",
		stage: "2-workloads",
		file:  "every-repo-deletes-merged-branches.tftest.hcl",
	})
}

// Scenario: Each configured repository's settings are planned
func TestEachConfiguredRepositorysSettingsArePlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Each configured repository's settings are planned",
		stage: "2-workloads",
		file:  "configured-repos.tftest.hcl",
		repos: "tackler-and-loom.repos.yaml",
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
		stage:   "2-workloads",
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
		stage:   "2-workloads",
		file:    "repo-taken-out.tftest.hcl",
		repos:   "tackler-and-loom.repos.yaml",
		planRun: "plan_without_loom",
		want: []string{
			`# module.repos.github_repository_settings.this["loom"] will be destroyed`,
			"Plan: 0 to add, 0 to change, 1 to destroy.",
		},
	})
}
