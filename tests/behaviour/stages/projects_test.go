// Behaviour tests for stage 2's GitHub Projects, one per scenario of the github-projects spec
// (openspec/specs/github-projects/spec.md), run as labels_test.go runs the labels' scenarios.
package stages_test

import "testing"

// Requirement: Stage 2 plans the configured projects

// Scenario: Each configured project is planned
func TestEachConfiguredProjectIsPlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:     "Each configured project is planned",
		stage:    "2-workloads",
		file:     "configured-projects.tftest.hcl",
		projects: "board-and-plain.projects.yaml",
	})
}

// Scenario: The Weave project is configured
func TestTheWeaveProjectIsConfigured(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The Weave project is configured",
		stage: "2-workloads",
		file:  "weave-project-configured.tftest.hcl",
	})
}
