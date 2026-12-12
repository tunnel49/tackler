// Behaviour tests for stage 1, one per scenario of the unit-folders spec
// (openspec/changes/stage-1-unit-folders/specs/unit-folders/spec.md). Each runs the scenario's
// .tftest.hcl in tests/behaviour/stages/1-resman/ with stand-in providers, as stages_test.go
// describes.
package stages_test

import "testing"

// Requirement: Stage 1 makes a folder for each unit

// Scenario: Each unit gets a folder inside units
func TestEachUnitGetsAFolderInsideUnits(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Each unit gets a folder inside units",
		stage: "1-resman",
		file:  "unit-folders.tftest.hcl",
		units: "weave-and-lab.units.yaml",
	})
}

// Scenario: Main's unit stays
func TestMainsUnitStays(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Main's unit stays",
		stage: "1-resman",
		file:  "main-unit-stays.tftest.hcl",
	})
}

// Requirement: Stage 2's read-write identity works inside each unit folder

// Scenario: The four roles on each unit folder
func TestTheFourRolesOnEachUnitFolder(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The four roles on each unit folder",
		stage: "1-resman",
		file:  "unit-folder-roles.tftest.hcl",
		units: "weave-and-lab.units.yaml",
	})
}
