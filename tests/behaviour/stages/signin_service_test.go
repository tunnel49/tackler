// Behaviour tests for where and how the sign-in service runs, one per scenario of the
// signin-service spec (openspec/changes/signin-deploy/specs/signin-service/spec.md). Each runs
// the scenario's .tftest.hcl with stand-in providers, as stages_test.go describes.
package stages_test

import "testing"

// Requirement: Stage 0 makes the image repository

// Scenario: The image repository is planned
func TestTheImageRepositoryIsPlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The image repository is planned",
		stage: "0-bootstrap",
		file:  "signin-repository.tftest.hcl",
	})
}
