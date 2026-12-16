// Behaviour tests for the stage-code scenarios on the seed project's APIs and folder `units`
// (openspec/specs/stage-code/spec.md).
package stages_test

import "testing"

// Requirement: Stage 0 turns on the seed project's APIs its objects use
// (openspec/specs/stage-code/spec.md)

// Scenario: The APIs stage 0 uses are turned on in the seed project
func TestTheAPIsStage0UsesAreTurnedOnInTheSeedProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The APIs stage 0 uses are turned on in the seed project",
		stage: "0-bootstrap",
		file:  "apis-turned-on.tftest.hcl",
	})
}

// Scenario: An API stage 0 stops managing stays on
func TestAnAPIStage0StopsManagingStaysOn(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "An API stage 0 stops managing stays on",
		stage: "0-bootstrap",
		file:  "apis-stay-on.tftest.hcl",
	})
}

// Requirement: Stage 0 makes the `units` folder

// Scenario: The units folder is made under the organization
func TestTheUnitsFolderIsMadeUnderTheOrganization(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The units folder is made under the organization",
		stage: "0-bootstrap",
		file:  "units-folder-made.tftest.hcl",
	})
}

// Scenario: Stage 0 needs no units folder input
func TestStage0NeedsNoUnitsFolderInput(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Stage 0 needs no units folder input",
		stage: "0-bootstrap",
		file:  "no-units-folder-input.tftest.hcl",
	})
}
