// Behaviour tests for the requirement "The configuration is FAST's dataset and nothing else"
// (openspec/changes/config-fast-dataset/specs/stage-code/spec.md): a stage refuses a file it
// doesn't read and a key it doesn't apply in the part of a dataset it reads, naming both.
package stages_test

import "testing"

// Scenario: A FAST key Tackler doesn't apply is refused
func TestAFASTKeyTacklerDoesntApplyIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A FAST key Tackler doesn't apply is refused",
		stage:      "0-bootstrap",
		file:       "refuse-fast-key.tftest.hcl",
		orgSetup:   "logs-project-with-services",
		failingRun: "fast_key_is_refused",
		want:       []string{"config/gcp/org-setup/projects/core/log-0.yaml holds services"},
	})
}

// Scenario: A FAST file Tackler doesn't read is refused
func TestAFASTFileTacklerDoesntReadIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A FAST file Tackler doesn't read is refused",
		stage:      "0-bootstrap",
		file:       "refuse-fast-file.tftest.hcl",
		orgSetup:   "with-billing-project",
		failingRun: "fast_file_is_refused",
		want:       []string{"config/gcp/org-setup/projects/core/billing-0.yaml"},
	})
}

// Scenario: A project key Tackler doesn't apply is refused
func TestAProjectKeyTacklerDoesntApplyIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A project key Tackler doesn't apply is refused",
		stage:          "2-workloads",
		file:           "refuse-project-key.tftest.hcl",
		projectFactory: "project-with-iam",
		failingRun:     "plan_with_a_project_key_not_applied",
		want:           []string{"config/gcp/project-factory/projects/weave/example.yaml holds iam"},
	})
}

// Scenario: The old configuration file is refused
func TestTheOldConfigurationFileIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "The old configuration file is refused",
		stage:      "0-bootstrap",
		file:       "refuse-old-config.tftest.hcl",
		plant:      map[string]string{"config/gcp/org.yaml": "old-org.yaml"},
		failingRun: "old_configuration_is_refused",
		want:       []string{"config/gcp/org.yaml"},
	})
}

// Scenario: The repository's configuration is read whole
// (Each stage planned with its test inputs and the repository's config/gcp/: the files that also
// compare the plans with those recorded before the move, before_move_test.go.)
func TestTheRepositorysConfigurationIsReadWhole(t *testing.T) {
	t.Parallel()
	for _, stage := range []string{"0-bootstrap", "1-resman", "2-workloads"} {
		t.Run(stage, func(t *testing.T) {
			t.Parallel()
			runScenario(t, scenario{
				name:  "The repository's configuration is read whole",
				stage: stage,
				file:  "before-move.tftest.hcl",
			})
		})
	}
}

// Scenario: A dataset file that isn't a YAML mapping is refused
// (Each stage once with a file that isn't valid YAML and once with a list, planted over a file
// of the part of a dataset it reads.)
func TestADatasetFileThatIsntAYAMLMappingIsRefused(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ stage, file, projectFactory, path string }{
		{"0-bootstrap", "refuse-not-a-mapping.tftest.hcl", "", "config/gcp/org-setup/organization/org-policies/iam.yaml"},
		{"1-resman", "refuse-not-a-mapping.tftest.hcl", "", "config/gcp/project-factory/folders/weave/.config.yaml"},
		{"2-workloads", "refuse-not-a-mapping.tftest.hcl", "test-projects", "config/gcp/project-factory/projects/weave/example.yaml"},
	} {
		for _, planted := range []string{"not-yaml.yaml", "a-list.yaml"} {
			t.Run(c.stage+"/"+planted, func(t *testing.T) {
				t.Parallel()
				runScenario(t, scenario{
					name:           "A dataset file that isn't a YAML mapping is refused",
					stage:          c.stage,
					file:           c.file,
					projectFactory: c.projectFactory,
					plant:          map[string]string{c.path: planted},
					failingRun:     "file_not_a_mapping_is_refused",
					want:           []string{c.path},
				})
			})
		}
	}
}

// Scenario: A file stage 2 doesn't read is refused
func TestAFileStage2DoesntReadIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:           "A file stage 2 doesn't read is refused",
		stage:          "2-workloads",
		file:           "refuse-unread-project-files.tftest.hcl",
		projectFactory: "stray-files",
		plant:          map[string]string{"config/gcp/project-factory/projects/weave/other.yml": "stray-other.yaml"},
		failingRun:     "unread_files_are_refused",
		want: []string{
			"config/gcp/project-factory/projects/stray.yaml",
			"config/gcp/project-factory/projects/weave/other.yml",
			"config/gcp/project-factory/projects/weave/sub/deep.yaml",
		},
	})
}
