// Behaviour tests for stage 2's projects, one per scenario of the unit-projects spec
// (openspec/specs/unit-projects/spec.md). Each runs the scenario's .tftest.hcl in
// tests/behaviour/stages/2-workloads/ with stand-in providers, as stages_test.go describes.
package stages_test

import (
	"regexp"
	"testing"
)

// Requirement: Stage 2 makes each listed project in its unit's folder

// Scenario: Main's unit lists no project
// (The plan succeeds, and the one object it adds is the repository's label: no project.)
func TestMainsUnitListsNoProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "Main's unit lists no project",
		stage:   "2-workloads",
		file:    "main-unit-no-project.tftest.hcl",
		planRun: "mains_unit_lists_no_project",
		want: []string{
			`# module.labels.github_label.this["tackler/tackler:smoke"] will be created`,
			"Plan: 1 to add, 0 to change, 0 to destroy.",
		},
	})
}

// Scenario: Each listed project is planned in its unit's folder
func TestEachListedProjectIsPlannedInItsUnitsFolder(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Each listed project is planned in its unit's folder",
		stage: "2-workloads",
		file:  "projects-in-unit-folders.tftest.hcl",
		units: "test-projects.units.yaml",
	})
}

// Requirement: A project's ID is random and kept for its life

// Scenario: A new project gets a random ID
func TestANewProjectGetsARandomID(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A new project gets a random ID",
		stage: "2-workloads",
		file:  "project-random-id.tftest.hcl",
		units: "test-projects.units.yaml",
	})
}

// Scenario: The ID is kept
// (Stage 2 reads its projects with file(), so the scenario file's helper module set-units/
// writes the stage copy's units.yaml between the apply and the plan; see id-kept.tftest.hcl.
// The file checks that both IDs are known in the new plan, kept from the apply; the plan is read
// as `tofu test -verbose` prints it: it adds and destroys nothing, so no project or ID is
// replaced.)
func TestTheIDIsKept(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "The ID is kept",
		stage:   "2-workloads",
		file:    "id-kept.tftest.hcl",
		units:   "test-projects.units.yaml",
		planRun: "plan_with_example_confidential",
		wantRE:  []string{`Plan: 0 to add, \d+ to change, 0 to destroy\.`},
	})
}

// Requirement: A project's display name and labels say what it is

// Scenario: Display name and labels of a planned project
func TestDisplayNameAndLabelsOfAPlannedProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Display name and labels of a planned project",
		stage: "2-workloads",
		file:  "project-display-name-and-labels.tftest.hcl",
		units: "test-projects.units.yaml",
	})
}

// Scenario: A changed class changes the labels in place
// (As "The ID is kept": the helper module set-units/ writes the stage copy's units.yaml between
// the apply and the plan; see changed-class.tftest.hcl. The plan is read as `tofu test -verbose`
// prints it: an update in place of t49-weave-example that changes its label data-class, and
// nothing else.)
func TestAChangedClassChangesTheLabelsInPlace(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "A changed class changes the labels in place",
		stage:   "2-workloads",
		file:    "changed-class.tftest.hcl",
		units:   "test-projects.units.yaml",
		planRun: "plan_with_example_confidential",
		want: []string{
			`# module.unit["weave"].google_project.this["example"] will be updated in-place`,
			`~ "data-class" = "internal" -> "confidential"`,
			"Plan: 0 to add, 1 to change, 0 to destroy.",
		},
	})
}

// Requirement: A project entry that breaks the rules is refused

// Scenario: A project without a data class is refused
// (The plan fails, so nothing is planned; its error names the unit and the project.)
func TestAProjectWithoutADataClassIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A project without a data class is refused",
		stage:      "2-workloads",
		file:       "no-data-class.tftest.hcl",
		units:      "no-data-class.units.yaml",
		failingRun: "plan_example_without_data_class",
		wantRE:     []string{`Error: [^!]*\bweave\b[^!]*\bexample\b|Error: [^!]*\bexample\b[^!]*\bweave\b`},
	})
}

// Scenario: A class outside the allowed values is refused
// (The plan fails, so nothing is planned; its error names the unit and the project. Once with
// trial's integrity tier critical, once with its data class secret.)
func TestAClassOutsideTheAllowedValuesIsRefused(t *testing.T) {
	t.Parallel()
	for _, units := range []string{"critical-tier.units.yaml", "secret-class.units.yaml"} {
		t.Run(units, func(t *testing.T) {
			t.Parallel()
			runScenario(t, scenario{
				name:       "A class outside the allowed values is refused",
				stage:      "2-workloads",
				file:       "class-outside-allowed.tftest.hcl",
				units:      units,
				failingRun: "plan_with_a_class_outside_the_allowed_values",
				wantRE:     []string{`Error: [^!]*\blab\b[^!]*\btrial\b|Error: [^!]*\btrial\b[^!]*\blab\b`},
			})
		})
	}
}

// Scenario: A name that doesn't fit is refused
// (The plan fails, so nothing is planned; its error names the unit and the project. Once with a
// project named Example in weave, once with one whose display name is 31 characters long.)
func TestANameThatDoesntFitIsRefused(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ units, project string }{
		{"upper-name.units.yaml", "Example"},
		{"long-name.units.yaml", "twenty-one-characters"},
	} {
		t.Run(c.units, func(t *testing.T) {
			t.Parallel()
			runScenario(t, scenario{
				name:       "A name that doesn't fit is refused",
				stage:      "2-workloads",
				file:       "name-does-not-fit.tftest.hcl",
				units:      c.units,
				failingRun: "plan_with_a_name_that_does_not_fit",
				wantRE:     []string{`Error: [^!]*\bweave\b[^!]*\b` + c.project + `\b|Error: [^!]*\b` + c.project + `\b[^!]*\bweave\b`},
			})
		})
	}
}

// Scenario: A display name of 30 characters is accepted
func TestADisplayNameOf30CharactersIsAccepted(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A display name of 30 characters is accepted",
		stage: "2-workloads",
		file:  "thirty-characters.tftest.hcl",
		units: "thirty-characters.units.yaml",
	})
}

// Requirement: Stage 2 turns on a project's APIs and never turns one off

// Scenario: The listed APIs are turned on
// (Each API is its own google_project_service in weave's module, keyed by the project and the
// API. The plan adds the repository's label, two random IDs, two projects and the two APIs,
// seven objects: so no other API, none in t49-lab-trial.)
func TestTheListedAPIsAreTurnedOn(t *testing.T) {
	t.Parallel()
	api := func(name string) string {
		return `# module\.unit\["weave"\]\.google_project_service\.\w+\["[^"]*example[^"]*` + regexp.QuoteMeta(name) +
			`[^"]*"\] will be created [^#]*? service = "` + regexp.QuoteMeta(name) + `"`
	}
	runScenario(t, scenario{
		name:    "The listed APIs are turned on",
		stage:   "2-workloads",
		file:    "listed-apis-on.tftest.hcl",
		units:   "test-projects.units.yaml",
		planRun: "the_listed_apis_are_turned_on",
		want:    []string{"Plan: 7 to add, 0 to change, 0 to destroy."},
		wantRE:  []string{api("run.googleapis.com"), api("storage.googleapis.com")},
	})
}

// Scenario: An API taken out stays on
// (The plan is read as `tofu test -verbose` prints it: each of weave's two API objects is set
// not to turn its API off when destroyed or removed (disable_on_destroy = false), nor the APIs
// that depend on it (disable_dependent_services = false).)
func TestAnAPITakenOutStaysOn(t *testing.T) {
	t.Parallel()
	var wantRE []string
	for _, name := range []string{"run.googleapis.com", "storage.googleapis.com"} {
		for _, setting := range []string{"disable_on_destroy", "disable_dependent_services"} {
			wantRE = append(wantRE, `# module\.unit\["weave"\]\.google_project_service\.\w+\["[^"]*`+regexp.QuoteMeta(name)+
				`[^"]*"\] will be created [^#]*? `+setting+` = false`)
		}
	}
	runScenario(t, scenario{
		name:    "An API taken out stays on",
		stage:   "2-workloads",
		file:    "api-stays-on.tftest.hcl",
		units:   "test-projects.units.yaml",
		planRun: "an_api_taken_out_stays_on",
		wantRE:  wantRE,
	})
}

// Requirement: A plan never deletes or replaces a project

// Scenario: A project taken out of the configuration
// (The helper module set-units/ writes the stage copy's units.yaml between the apply and the
// plan; see project-taken-out.tftest.hcl. The plan fails, and its error names trial.)
func TestAProjectTakenOutOfTheConfiguration(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A project taken out of the configuration",
		stage:      "2-workloads",
		file:       "project-taken-out.tftest.hcl",
		units:      "test-projects.units.yaml",
		failingRun: "plan_without_trial",
		wantRE:     []string{`Error: [^!]*\btrial\b`},
	})
}

// Scenario: A rename without its moved block fails
// (The helper module set-units/ writes the stage copy's units.yaml between the apply and the
// plan; see rename-without-moved.tftest.hcl. The plan fails, and its error names example.)
func TestARenameWithoutItsMovedBlockFails(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A rename without its moved block fails",
		stage:      "2-workloads",
		file:       "rename-without-moved.tftest.hcl",
		units:      "test-projects.units.yaml",
		failingRun: "plan_with_demo_and_no_moved_block",
		wantRE:     []string{`Error: [^!]*\bexample\b`},
	})
}
