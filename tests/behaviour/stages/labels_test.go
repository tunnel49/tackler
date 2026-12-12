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

// Requirement: A changed label is corrected in place

// Scenario: A new colour updates the label in place
// (Stage 2 reads its labels with file(), so the scenario file's helper module set-labels/
// writes the stage copy's labels.yaml between the apply and the plan; see new-colour.tftest.hcl.
// The plan is read as `tofu test -verbose` prints it: an update in place of tackler:smoke that
// keeps its ID and changes its colour only (repository and description hidden as unchanged),
// and nothing else.)
func TestANewColourUpdatesTheLabelInPlace(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "A new colour updates the label in place",
		stage:   "2-workloads",
		file:    "new-colour.tftest.hcl",
		labels:  "tackler-and-loom.labels.yaml",
		planRun: "plan_with_the_new_colour",
		want: []string{
			`# module.labels.github_label.this["tackler/tackler:smoke"] will be updated in-place
			~ resource "github_label" "this" {
			    ~ color = "0e8a16" -> "ff0000"
			      id    = "1"
			      name  = "tackler:smoke"
			      # (2 unchanged attributes hidden)
			  }`,
			"Plan: 0 to add, 1 to change, 0 to destroy.",
		},
	})
}

// Requirement: Only a label taken out of the configuration is deleted

// Scenario: A label taken out is deleted, the others kept
// (As "A new colour updates the label in place": the helper module set-labels/ writes the
// stage copy's labels.yaml without loom:test between the apply and the plan, and the plan is
// read as `tofu test -verbose` prints it; see label-taken-out.tftest.hcl.)
func TestALabelTakenOutIsDeletedTheOthersKept(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "A label taken out is deleted, the others kept",
		stage:   "2-workloads",
		file:    "label-taken-out.tftest.hcl",
		labels:  "tackler-and-loom.labels.yaml",
		planRun: "plan_without_loom_test",
		want: []string{
			`# module.labels.github_label.this["loom/loom:test"] will be destroyed`,
			"Plan: 0 to add, 0 to change, 1 to destroy.",
		},
	})
}
