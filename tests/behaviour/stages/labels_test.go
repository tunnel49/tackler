// Behaviour tests for stage 2's labels, one per scenario of the github-labels spec
// (openspec/changes/stage-2-labels/specs/github-labels/spec.md). Each runs the scenario's
// .tftest.hcl in tests/behaviour/stages/2-workloads/ with stand-in providers, as
// stages_test.go describes; Tackler's provider comes from the harness's mirror.
package stages_test

import "testing"

// Requirement: Stage 2 plans the configured labels

// Scenario: Main's smoke label stays
func TestMainsSmokeLabelStays(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Main's smoke label stays",
		stage: "2-workloads",
		file:  "main-smoke-label-stays.tftest.hcl",
	})
}

// Scenario: Each configured label is planned
func TestEachConfiguredLabelIsPlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:   "Each configured label is planned",
		stage:  "2-workloads",
		file:   "configured-labels.tftest.hcl",
		labels: "tackler-and-loom.labels.yaml",
	})
}

// Scenario: A label without a description gets an empty one
func TestALabelWithoutADescriptionGetsAnEmptyOne(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:   "A label without a description gets an empty one",
		stage:  "2-workloads",
		file:   "empty-description.tftest.hcl",
		labels: "tackler-and-loom.labels.yaml",
	})
}
