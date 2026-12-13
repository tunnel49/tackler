// Behaviour tests for where and how the sign-in service runs, one per scenario of the
// signin-service spec (openspec/changes/signin-deploy/specs/signin-service/spec.md). Each runs
// the scenario's .tftest.hcl with stand-in providers, as stages_test.go describes.
package stages_test

import "testing"

// signinService is the sign-in service's address in stage 2: every whole plan of stage 2 holds
// it, so the scenarios of other specs that read a whole plan leave it out.
const signinService = "google_cloud_run_v2_service.tackler"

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

// Requirement: Stage 0 makes the service's own account

// Scenario: The service's account is planned
func TestTheServicesAccountIsPlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The service's account is planned",
		stage: "0-bootstrap",
		file:  "signin-account.tftest.hcl",
	})
}

// Requirement: Stage 2 runs the sign-in service from the built image

// Scenario: The service is planned
func TestTheServiceIsPlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The service is planned",
		stage: "2-workloads",
		file:  "service-planned.tftest.hcl",
	})
}
