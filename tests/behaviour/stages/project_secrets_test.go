// Behaviour tests for stage 2-project-factory's secrets, one per scenario of the unit-projects spec
// (openspec/specs/unit-projects/spec.md). Each but one runs the scenario's .tftest.hcl in
// tests/behaviour/stages/2-project-factory/ with stand-in providers, as stages_test.go describes.
package stages_test

import (
	"strings"
	"testing"
)

// Requirement: Stage 2 makes a project's listed secrets, without a value

// Scenario: A listed secret is planned in its project
func TestAListedSecretIsPlannedInItsProject(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A listed secret is planned in its project",
		stage: "2-project-factory",
		file:  "listed-secret.tftest.hcl",
		units: "secrets.project-factory",
	})
}

// Scenario: Stage 2 has no secret's value
func TestStage2HasNoSecretsValue(t *testing.T) {
	t.Parallel()
	secret := false
	for _, b := range blocks(readStage(t, "2-project-factory")) {
		secret = secret || b.typ == "google_secret_manager_secret"
		if strings.HasPrefix(b.typ, "google_secret_manager_") && strings.Contains(b.typ, "version") {
			t.Errorf("the stage declares %s %s: a secret's value would be in its plan or state", b.kind, b.typ)
		}
	}
	if !secret {
		t.Error("read no secret in the stage's code")
	}
}

// Scenario: A secret taken out of the configuration
// (The helper module set-units/ writes the stage copy's config/gcp/project-factory/ between the
// apply and the plan; see secret-taken-out.tftest.hcl. The plan fails, and its error names api-key.)
func TestASecretTakenOutOfTheConfiguration(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A secret taken out of the configuration",
		stage:      "2-project-factory",
		file:       "secret-taken-out.tftest.hcl",
		units:      "secrets.project-factory",
		failingRun: "plan_without_the_secret",
		wantRE:     []string{`Error: [^!]*google_secret_manager_secret\.this\[\\?"api-key\\?"\]`},
	})
}

// Requirement: A secret's grants go to the listed members and GitHub environments

// Scenario: A secret granted to a GitHub environment and a group
func TestASecretGrantedToAGitHubEnvironmentAndAGroup(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A secret granted to a GitHub environment and a group",
		stage: "2-project-factory",
		file:  "secret-grants.tftest.hcl",
		units: "secrets.project-factory",
	})
}

// Requirement: Loom's project holds Loom's secrets

// Scenario: Each of Loom's secrets, for its one environment
func TestEachOfLoomsSecretsForItsOneEnvironment(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "Each of Loom's secrets, for its one environment",
		stage:   "2-project-factory",
		file:    "loom-secrets.tftest.hcl",
		planRun: "each_of_looms_secrets_for_its_one_environment",
		wantRE:  []string{`service = "secretmanager\.googleapis\.com"`},
	})
}

// Requirement: Weave's Renovate log job signs in to read its one secret

// Scenario: Renovate's log job signs in from weave's main only
func TestRenovatesLogJobSignsInFromWeavesMainOnly(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Renovate's log job signs in from weave's main only",
		stage: "2-project-factory",
		file:  "renovate-log-sign-in.tftest.hcl",
	})
}
