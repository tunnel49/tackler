// Behaviour tests for stage 2's DNS at Gandi, one per scenario of the dns-records spec
// (openspec/changes/stage-2-dns-records/specs/dns-records/spec.md). Each runs the scenario's
// .tftest.hcl in tests/behaviour/stages/2-workloads/ with stand-in providers, as stages_test.go
// describes.
package stages_test

import "testing"

// Requirement: Stage 2 makes each listed record set

// Scenario: Main's configuration manages no zone
// (The plan succeeds, and the one object it adds is the repository's label: no record set, no
// marker.)
func TestMainsConfigurationManagesNoZone(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "Main's configuration manages no zone",
		stage:   "2-workloads",
		file:    "main-dns-no-zone.tftest.hcl",
		planRun: "mains_configuration_manages_no_zone",
		want: []string{
			`# module.labels.github_label.this["tackler/tackler:smoke"] will be created`,
			"Plan: 1 to add, 0 to change, 0 to destroy.",
		},
	})
}
