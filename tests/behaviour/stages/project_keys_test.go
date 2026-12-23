// Behaviour tests for stage 2-project-factory's keys and GitHub identities, one per scenario of
// the unit-projects spec (openspec/specs/unit-projects/spec.md). Each runs the scenario's
// .tftest.hcl in tests/behaviour/stages/2-project-factory/ with stand-in providers, as
// stages_test.go describes.
package stages_test

import "testing"

// Requirement: Stage 2 makes a project's listed keys, opaque and kept

// Scenario: A listed key is planned in its key ring
func TestAListedKeyIsPlannedInItsKeyRing(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A listed key is planned in its key ring",
		stage: "2-project-factory",
		file:  "listed-key.tftest.hcl",
		units: "keys.project-factory",
	})
}

// Scenario: A key taken out of the configuration
// (The helper module set-units/ writes the stage copy's config/gcp/project-factory/ between the
// apply and the plan; see key-taken-out.tftest.hcl. The plan fails, and its error names files.)
func TestAKeyTakenOutOfTheConfiguration(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A key taken out of the configuration",
		stage:      "2-project-factory",
		file:       "key-taken-out.tftest.hcl",
		units:      "keys.project-factory",
		failingRun: "plan_without_the_key",
		wantRE:     []string{`Error: [^!]*google_kms_crypto_key\.this\[\\?"vault/files\\?"\]`},
	})
}

// Requirement: A project's GitHub provider is made as its configuration says

// Scenario: A GitHub provider as configured
func TestAGitHubProviderAsConfigured(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A GitHub provider as configured",
		stage: "2-project-factory",
		file:  "github-provider.tftest.hcl",
		units: "keys.project-factory",
	})
}

// Requirement: A key's grants go to the listed members and GitHub environments

// Scenario: A key granted to a GitHub environment
func TestAKeyGrantedToAGitHubEnvironment(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A key granted to a GitHub environment",
		stage: "2-project-factory",
		file:  "key-grant.tftest.hcl",
		units: "keys.project-factory",
	})
}

// Requirement: Loom's project holds the sandbox's artifact key

// Scenario: The sandbox's key, for Loom's main environments only
func TestTheSandboxsKeyForLoomsMainEnvironmentsOnly(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The sandbox's key, for Loom's main environments only",
		stage: "2-project-factory",
		file:  "loom-sandbox-key.tftest.hcl",
	})
}

// Requirement: The sandbox's jobs sign in only from a flow's run or a push

// Scenario: The sandbox's jobs, by who started the run
func TestTheSandboxsJobsByWhoStartedTheRun(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The sandbox's jobs, by who started the run",
		stage: "2-project-factory",
		file:  "loom-sandbox-starts.tftest.hcl",
	})
}
