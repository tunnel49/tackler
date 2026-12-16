// Behaviour tests for stage 2's projects, one per scenario of the unit-projects spec
// (openspec/specs/unit-projects/spec.md). Each runs the scenario's .tftest.hcl in
// tests/behaviour/stages/2-workloads/ with stand-in providers, as stages_test.go describes.
package stages_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Requirement: Stage 2 makes each listed project in its unit's folder

// Scenario: Main's unit lists no project
// (The plan succeeds, and the objects it adds are the repository's labels, the sign-in service
// (openspec/specs/signin-service) and the settings of the three repositories in
// config/github/repos.yaml (openspec/specs/github-repo-settings): no project.)
func TestMainsUnitListsNoProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "Main's unit lists no project",
		stage:   "2-workloads",
		file:    "main-unit-no-project.tftest.hcl",
		planRun: "mains_unit_lists_no_project",
		want: []string{
			`# module.labels.github_label.this["tackler/tackler:smoke"] will be created`,
			`# module.labels.github_label.this["tackler/tackler:manual"] will be created`,
			"Plan: 6 to add, 0 to change, 0 to destroy.",
		},
	})
}

// Scenario: Each listed project is planned in its unit's folder
func TestEachListedProjectIsPlannedInItsUnitsFolder(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "Each listed project is planned in its unit's folder",
		stage:          "2-workloads",
		file:           "projects-in-unit-folders.tftest.hcl",
		projectFactory: "test-projects",
	})
}

// Scenario: Projects of a unit the configuration doesn't list are refused
func TestProjectsOfAUnitTheConfigurationDoesntListAreRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "Projects of a unit the configuration doesn't list are refused",
		stage:          "2-workloads",
		file:           "refuse-projects-without-unit.tftest.hcl",
		projectFactory: "project-without-unit",
		failingRun:     "projects_without_unit_are_refused",
		want:           []string{"config/gcp/project-factory/projects/loom/"},
	})
}

// Requirement: A project's ID is random and kept for its life

// Scenario: A new project gets a random ID
func TestANewProjectGetsARandomID(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A new project gets a random ID",
		stage:          "2-workloads",
		file:           "project-random-id.tftest.hcl",
		projectFactory: "test-projects",
	})
}

// Scenario: The ID is kept
// (Stage 2 reads its projects with file(), so the scenario file's helper module set-projects/
// rewrites the stage copy's project files between the apply and the plan; see id-kept.tftest.hcl.
// The file checks that both IDs are known in the new plan, kept from the apply; the plan is read
// as `tofu test -verbose` prints it: it adds and destroys nothing, so no project or ID is
// replaced.)
func TestTheIDIsKept(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "The ID is kept",
		stage:          "2-workloads",
		file:           "id-kept.tftest.hcl",
		projectFactory: "test-projects",
		planRun:        "plan_with_example_confidential",
		wantRE:         []string{`Plan: 0 to add, \d+ to change, 0 to destroy\.`},
	})
}

// Requirement: A project's display name and labels say what it is

// Scenario: Display name and labels of a planned project
func TestDisplayNameAndLabelsOfAPlannedProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "Display name and labels of a planned project",
		stage:          "2-workloads",
		file:           "project-display-name-and-labels.tftest.hcl",
		projectFactory: "test-projects",
	})
}

// Scenario: A changed class changes the labels in place
// (As "The ID is kept": the helper module set-projects/ rewrites the stage copy's project files between
// the apply and the plan; see changed-class.tftest.hcl. The plan is read as `tofu test -verbose`
// prints it: an update in place of t49-weave-example that changes its label data-class, and
// nothing else.)
func TestAChangedClassChangesTheLabelsInPlace(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A changed class changes the labels in place",
		stage:          "2-workloads",
		file:           "changed-class.tftest.hcl",
		projectFactory: "test-projects",
		planRun:        "plan_with_example_confidential",
		want: []string{
			`# module.unit["weave"].module.project["example"].google_project.this will be updated in-place`,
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
		name:           "A project without a data class is refused",
		stage:          "2-workloads",
		file:           "no-data-class.tftest.hcl",
		projectFactory: "no-data-class",
		failingRun:     "plan_example_without_data_class",
		wantRE:         []string{`Error: [^!]*\bweave\b[^!]*\bexample\b|Error: [^!]*\bexample\b[^!]*\bweave\b`},
	})
}

// Scenario: A class outside the allowed values is refused
// (The plan fails, so nothing is planned; its error names the unit and the project. Once with
// trial's integrity tier critical, once with its data class secret.)
func TestAClassOutsideTheAllowedValuesIsRefused(t *testing.T) {
	t.Parallel()
	for _, dataset := range []string{"critical-tier", "secret-class"} {
		t.Run(dataset, func(t *testing.T) {
			t.Parallel()
			runScenario(t, scenario{
				name:           "A class outside the allowed values is refused",
				stage:          "2-workloads",
				file:           "class-outside-allowed.tftest.hcl",
				projectFactory: dataset,
				failingRun:     "plan_with_a_class_outside_the_allowed_values",
				wantRE:         []string{`Error: [^!]*\blab\b[^!]*\btrial\b|Error: [^!]*\btrial\b[^!]*\blab\b`},
			})
		})
	}
}

// Scenario: Another label is refused
// (openspec/changes/config-fast-dataset/specs/unit-projects/spec.md: the plan fails, so nothing
// is planned; its error names the unit, the project and the label.)
func TestAnotherLabelIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "Another label is refused",
		stage:          "2-workloads",
		file:           "another-label.tftest.hcl",
		projectFactory: "team-label",
		failingRun:     "plan_with_another_label",
		wantRE:         []string{`Error: [^!]*\bweave\b[^!]*\bexample\b[^!]*\bteam\b`},
	})
}

// Scenario: A name that doesn't fit is refused
// (The plan fails, so nothing is planned; its error names the unit and the project. Once with a
// project named Example in weave, once with one whose display name is 31 characters long.)
func TestANameThatDoesntFitIsRefused(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ dataset, project string }{
		{"upper-name", "Example"},
		{"long-name", "twenty-one-characters"},
	} {
		t.Run(c.dataset, func(t *testing.T) {
			t.Parallel()
			runScenario(t, scenario{
				name:           "A name that doesn't fit is refused",
				stage:          "2-workloads",
				file:           "name-does-not-fit.tftest.hcl",
				projectFactory: c.dataset,
				failingRun:     "plan_with_a_name_that_does_not_fit",
				wantRE:         []string{`Error: [^!]*\bweave\b[^!]*\b` + c.project + `\b|Error: [^!]*\b` + c.project + `\b[^!]*\bweave\b`},
			})
		})
	}
}

// Scenario: A display name of 30 characters is accepted
func TestADisplayNameOf30CharactersIsAccepted(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A display name of 30 characters is accepted",
		stage:          "2-workloads",
		file:           "thirty-characters.tftest.hcl",
		projectFactory: "thirty-characters",
	})
}

// Requirement: Stage 2 turns on a project's APIs and never turns one off

// weaveExampleAPI matches the address of an API object of weave's example in a plan as
// `tofu test -verbose` prints it: in weave's module, with example in its address.
const weaveExampleAPI = `# module\.unit\["weave"\]\S*(example\S*google_project_service|google_project_service\S*example)\S*`

// Scenario: The listed APIs are turned on
// (Each API is its own google_project_service in weave's module, with example in its address.
// The plan adds the repository's two labels, the sign-in service, the three repositories'
// settings, two random IDs, two projects and the two APIs, twelve objects: so no other API,
// none in t49-lab-trial.)
func TestTheListedAPIsAreTurnedOn(t *testing.T) {
	t.Parallel()
	api := func(name string) string {
		return weaveExampleAPI + ` will be created [^#]*? service = "` + regexp.QuoteMeta(name) + `"`
	}
	runScenario(t, scenario{
		name:           "The listed APIs are turned on",
		stage:          "2-workloads",
		file:           "listed-apis-on.tftest.hcl",
		projectFactory: "test-projects",
		planRun:        "the_listed_apis_are_turned_on",
		want:           []string{"Plan: 12 to add, 0 to change, 0 to destroy."},
		wantRE:         []string{api("run.googleapis.com"), api("storage.googleapis.com")},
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
			// The plan lists an object's attributes by name: both settings before service.
			wantRE = append(wantRE, weaveExampleAPI+` will be created [^#]*? `+setting+` = false [^#]*? service = "`+regexp.QuoteMeta(name)+`"`)
		}
	}
	runScenario(t, scenario{
		name:           "An API taken out stays on",
		stage:          "2-workloads",
		file:           "api-stays-on.tftest.hcl",
		projectFactory: "test-projects",
		planRun:        "an_api_taken_out_stays_on",
		wantRE:         wantRE,
	})
}

// Requirement: A plan never deletes or replaces a project

// Scenario: A project taken out of the configuration
// (The helper module set-projects/ rewrites the stage copy's project files between the apply and the
// plan; see project-taken-out.tftest.hcl. The plan fails, and its error names trial.)
func TestAProjectTakenOutOfTheConfiguration(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A project taken out of the configuration",
		stage:          "2-workloads",
		file:           "project-taken-out.tftest.hcl",
		projectFactory: "test-projects",
		failingRun:     "plan_without_trial",
		wantRE:         []string{`Error: [^!]*\btrial\b`},
	})
}

// Scenario: A rename without its moved block fails
// (The helper module set-projects/ rewrites the stage copy's project files between the apply and the
// plan; see rename-without-moved.tftest.hcl. The plan fails, and its error names example.)
func TestARenameWithoutItsMovedBlockFails(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A rename without its moved block fails",
		stage:          "2-workloads",
		file:           "rename-without-moved.tftest.hcl",
		projectFactory: "test-projects",
		failingRun:     "plan_with_demo_and_no_moved_block",
		wantRE:         []string{`Error: [^!]*\bexample\b`},
	})
}

// Scenario: A rename with its moved block keeps the project
// (The moved block can't be in the code from the first run, and stand-in providers keep no
// state between `tofu test` files, so this scenario runs on a liveStage, plain tofu. Google
// isn't stood in for beyond the handed-on object, so the apply with the test projects is stood in
// for: the labels are applied against the fake GitHub API, and the objects the apply would leave
// for the projects are written into the state (appliedTestProjects). The plan then runs with
// -refresh=false, reading no project live.)
func TestARenameWithItsMovedBlockKeepsTheProject(t *testing.T) {
	t.Parallel()
	api := githubapi.New(t)
	api.SetRepo("tunnel49/tackler")
	s := newLiveStage(t, "2-workloads", api, handedOnWeaveAndLab)
	testInputs := append([]string{"-input=false"}, stage2Inputs...)

	// Applied with the test inputs and the test projects.
	s.plantDataset("2-workloads", "test-projects", "config/gcp/project-factory")
	s.must(append([]string{"apply", "-auto-approve", "-target=module.labels"}, testInputs...)...)
	appliedTestProjects(t, s)

	// Planned again with example renamed to demo and the moved block.
	s.plantDataset("2-workloads", "demo-and-trial", "config/gcp/project-factory")
	s.plant("2-workloads", "rename-example-to-demo.moved.tf", "tofu/2-workloads/maintenance.tf")
	s.must(append([]string{"plan", "-refresh=false", "-out=rename"}, testInputs...)...)

	const (
		from = `module.unit["weave"].module.project["example"].google_project.this`
		to   = `module.unit["weave"].module.project["demo"].google_project.this`
	)
	var renamed *planChange
	changes := s.changes("rename")
	for i, c := range changes {
		switch {
		case c.Address == to:
			renamed = &changes[i]
		case c.Address == signinService || listedSettings[c.Address]: // not applied: the first apply targets module.labels
		case !slices.Equal(c.Change.Actions, []string{"no-op"}):
			t.Errorf("the plan proposes %v for %s, want no change but the project's update", c.Change.Actions, c.Address)
		}
	}
	if renamed == nil {
		t.Fatalf("the plan has no change for %s, want the project updated in place: %+v", to, changes)
	}
	if renamed.PreviousAddress != from || !slices.Equal(renamed.Change.Actions, []string{"update"}) {
		t.Fatalf("the plan proposes %v for %s (previous address %q), want an in-place update of the project at %s",
			renamed.Change.Actions, to, renamed.PreviousAddress, from)
	}
	before, after := renamed.Change.Before, renamed.Change.After
	if before["project_id"] != "t49-abc123" || after["project_id"] != "t49-abc123" {
		t.Errorf("the update changes the ID from %v to %v, want t49-abc123 kept", before["project_id"], after["project_id"])
	}
	if after["name"] != "t49-weave-demo" {
		t.Errorf("the update changes the display name to %v, want t49-weave-demo", after["name"])
	}
	beforeLabels, _ := before["labels"].(map[string]any)
	afterLabels, _ := after["labels"].(map[string]any)
	if afterLabels["tackler-role"] != "demo" {
		t.Errorf("the update changes the label tackler-role to %v, want demo", afterLabels["tackler-role"])
	}
	for k, v := range beforeLabels {
		if k != "tackler-role" && afterLabels[k] != v {
			t.Errorf("the update changes the label %s from %v to %v, want only tackler-role changed", k, v, afterLabels[k])
		}
	}
}

// handedOnWeaveAndLab is the stand-in outputs/1-resman.json that hands on the unit folders
// 222222222222 (weave) and 333333333333 (lab).
const handedOnWeaveAndLab = `{"units":{"weave":"222222222222","lab":"333333333333"}}`

// appliedTestProjects writes into the stage copy's local state what an apply with the test
// inputs and the test projects leaves for the projects (pushed as a new serial of its state): for each project its random ID (abc123
// for weave's example, def456 for lab's trial), the project and its APIs.
func appliedTestProjects(t *testing.T, s *liveStage) {
	t.Helper()
	var state map[string]any
	if err := json.Unmarshal([]byte(s.must("state", "pull")), &state); err != nil {
		t.Fatalf("the stage copy's state: %v", err)
	}
	const (
		google = `provider["registry.opentofu.org/hashicorp/google"]`
		random = `provider["registry.opentofu.org/hashicorp/random"]`
	)
	resources, _ := state["resources"].([]any)
	for _, p := range []struct {
		unit, folder, name, id, tier, class string
		apis                                []string
	}{
		{"weave", "222222222222", "example", "abc123", "product", "internal", []string{"run.googleapis.com", "storage.googleapis.com"}},
		{"lab", "333333333333", "trial", "def456", "sandbox", "public", nil},
	} {
		module := fmt.Sprintf(`module.unit[%q].module.project[%q]`, p.unit, p.name)
		projectID := "t49-" + p.id
		labels := map[string]any{
			"managed-by":     "tackler",
			"tackler-stage":  "2-workloads",
			"tackler-unit":   p.unit,
			"tackler-role":   p.name,
			"integrity-tier": p.tier,
			"data-class":     p.class,
		}
		resources = append(resources,
			stateResource(module, "random_string", "id", random, 2, map[string]any{
				"id": p.id, "result": p.id, "length": 6, "lower": true, "numeric": true, "number": true,
				"upper": false, "special": false, "min_lower": 0, "min_numeric": 0, "min_special": 0,
				"min_upper": 0, "keepers": nil, "override_special": nil,
			}),
			stateResource(module, "google_project", "this", google, 1, map[string]any{
				"id": "projects/" + projectID, "project_id": projectID, "name": "t49-" + p.unit + "-" + p.name,
				"folder_id": p.folder, "billing_account": "0A0A0A-1B1B1B-2C2C2C", "number": "123456789012",
				"labels": labels, "effective_labels": labels, "terraform_labels": labels,
				"deletion_policy": "PREVENT", "auto_create_network": true, "org_id": nil, "tags": nil, "timeouts": nil,
			}),
		)
		if len(p.apis) > 0 {
			var instances []any
			for _, api := range p.apis {
				instances = append(instances, map[string]any{
					"index_key": api, "schema_version": 0, "sensitive_attributes": []any{},
					"attributes": map[string]any{
						"id": projectID + "/" + api, "project": projectID, "service": api,
						"disable_on_destroy": false, "disable_dependent_services": false,
						"deletion_policy": "DELETE", "timeouts": nil,
					},
				})
			}
			resources = append(resources, map[string]any{
				"module": module, "mode": "managed", "type": "google_project_service", "name": "this",
				"provider": google, "instances": instances,
			})
		}
	}
	state["resources"] = resources
	state["serial"] = state["serial"].(float64) + 1
	out, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	pushed := filepath.Join(t.TempDir(), "applied.tfstate")
	if err := os.WriteFile(pushed, out, 0o644); err != nil {
		t.Fatal(err)
	}
	s.must("state", "push", pushed)
}

// stateResource is one managed resource of a state file with a single instance.
func stateResource(module, typ, name, provider string, schemaVersion int, attributes map[string]any) map[string]any {
	return map[string]any{
		"module": module, "mode": "managed", "type": typ, "name": name, "provider": provider,
		"instances": []any{map[string]any{
			"schema_version": schemaVersion, "sensitive_attributes": []any{}, "attributes": attributes,
		}},
	}
}

// Requirement: A unit stage 1 has not handed on gets no projects, by name

// Scenario: A unit not yet handed on is named
// (A plan's warning is a check block that fails; tofu test fails a run with it, as an error. So
// unit-not-handed-on.tftest.hcl's first run, which must pass (tofu test's summary: 1 passed,
// 1 failed), expects the check to fail and checks that the plan otherwise succeeds with
// t49-weave-example only; its second run doesn't expect it, and its message must name lab and
// say that stage 1 has not handed it on.)
func TestAUnitNotYetHandedOnIsNamed(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A unit not yet handed on is named",
		stage:          "2-workloads",
		file:           "unit-not-handed-on.tftest.hcl",
		projectFactory: "test-projects",
		failingRun:     "warning_names_lab",
		want:           []string{"1 passed, 1 failed"},
		wantRE: []string{
			`Error: Check block assertion failed [^!]*\blab\b[^!]*\bnot (yet )?handed\b|Error: Check block assertion failed [^!]*\bnot (yet )?handed\b[^!]*\blab\b`,
		},
	})
}

// Scenario: A unit with no project not yet handed on is named
// (As "A unit not yet handed on is named": the first run expects the check to fail and checks the
// plan otherwise; the second's message must name docs and say that stage 1 has not handed it on.)
func TestAUnitWithNoProjectNotYetHandedOnIsNamed(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A unit with no project not yet handed on is named",
		stage:          "2-workloads",
		file:           "unit-without-projects-not-handed-on.tftest.hcl",
		projectFactory: "docs-without-projects",
		failingRun:     "warning_names_docs",
		want:           []string{"1 passed, 1 failed"},
		wantRE: []string{
			`Error: Check block assertion failed [^!]*\bdocs\b[^!]*\bnot (yet )?handed\b|Error: Check block assertion failed [^!]*\bnot (yet )?handed\b[^!]*\bdocs\b`,
		},
	})
}

// Scenario: No warning when every unit is handed on
// (every-unit-handed-on.tftest.hcl's run expects no failure, and tofu test fails a run whose
// check block fails: so the run passes only if no unit is said not to be handed on.)
func TestNoWarningWhenEveryUnitIsHandedOn(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "No warning when every unit is handed on",
		stage:          "2-workloads",
		file:           "every-unit-handed-on.tftest.hcl",
		projectFactory: "test-projects",
	})
}
