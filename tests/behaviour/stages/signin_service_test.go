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

// Scenario: An image not named by digest is refused
// (one case per file: signin_image = latest, then sha256:abc. A plan that fails plans nothing.)
func TestAnImageNotNamedByDigestIsRefused(t *testing.T) {
	t.Parallel()
	for _, file := range []string{"image-tag-refused.tftest.hcl", "image-short-digest-refused.tftest.hcl"} {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			runScenario(t, scenario{
				name:       "An image not named by digest is refused",
				stage:      "2-workloads",
				file:       file,
				failingRun: "an_image_not_named_by_digest_is_refused",
				want:       []string{"signin_image"},
			})
		})
	}
}

// Requirement: The service runs at most one instance

// Scenario: One instance at most
func TestOneInstanceAtMost(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "One instance at most",
		stage: "2-workloads",
		file:  "one-instance.tftest.hcl",
	})
}

// Requirement: Anyone can reach the service without an access grant

// Scenario: The invoker check is off and ingress is open
func TestTheInvokerCheckIsOffAndIngressIsOpen(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The invoker check is off and ingress is open",
		stage: "2-workloads",
		file:  "invoker-check-off.tftest.hcl",
	})
}
