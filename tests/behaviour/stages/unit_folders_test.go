// Behaviour tests for the unit folders, one per scenario of the unit-folders spec
// (openspec/specs/unit-folders/spec.md). Each runs the scenario's .tftest.hcl in
// tests/behaviour/stages/<stage>/ with stand-in providers, as stages_test.go describes, or reads
// the stage's code.
package stages_test

import "testing"

// Requirement: Stage 0 makes a folder for each unit

// Scenario: Each unit gets a folder inside units
func TestEachUnitGetsAFolderInsideUnits(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Each unit gets a folder inside units",
		stage: "0-org-setup",
		file:  "unit-folders.tftest.hcl",
		units: "weave-and-lab.project-factory",
	})
}

// Scenario: Main's unit stays
func TestMainsUnitStays(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Main's unit stays",
		stage: "0-org-setup",
		file:  "main-unit-stays.tftest.hcl",
	})
}

// Requirement: A plan never deletes a unit folder

// Scenario: A unit taken out of the configuration
// (Stage 0 reads its units with fileset(), so the scenario file's helper module take-lab-out/ writes
// the stage copy's config/gcp/project-factory/ between the apply and the plan; see unit-taken-out.tftest.hcl.)
func TestAUnitTakenOutOfTheConfiguration(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A unit taken out of the configuration",
		stage:      "0-org-setup",
		file:       "unit-taken-out.tftest.hcl",
		units:      "weave-and-lab.project-factory",
		failingRun: "plan_with_weave_only",
		want:       []string{`google_folder.unit["lab"]`},
	})
}
