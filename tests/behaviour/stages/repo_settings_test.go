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
