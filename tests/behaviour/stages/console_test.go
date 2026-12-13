// Behaviour tests for the console's objects in stage 0, one per scenario of the stage-code and
// stage-access specs that console-sign-in adds (openspec/changes/archive/2026-12-13-console-sign-in/specs/). Each
// runs the scenario's .tftest.hcl in tests/behaviour/stages/0-bootstrap/ with stand-in
// providers, as stages_test.go describes.
package stages_test

import "testing"

// Requirement: Stage 0 makes the console's image repository, identity and secret

// Scenario: The console's objects are made
// (The plan's part runs in the scenario file; that no stage code holds a secret version is read
// from the code.)
func TestTheConsolesObjectsAreMade(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The console's objects are made",
		stage: "0-bootstrap",
		file:  "console-objects.tftest.hcl",
	})
	for _, b := range blocks(readStage(t, "0-bootstrap")) {
		if b.kind == "resource" && b.typ == "google_secret_manager_secret_version" {
			t.Errorf("Scenario %q: %s:%d: resource %q %q puts a secret's value in stage code", "The console's objects are made", b.file, b.line, b.typ, b.name)
		}
	}
}

// Requirement: Stage 0 runs the console on Cloud Run, from the image by digest

// Scenario: The service runs the image by digest
func TestTheServiceRunsTheImageByDigest(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The service runs the image by digest",
		stage: "0-bootstrap",
		file:  "console-service.tftest.hcl",
	})
}

// Scenario: No digest, no service
func TestNoDigestNoService(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "No digest, no service",
		stage: "0-bootstrap",
		file:  "console-no-image.tftest.hcl",
	})
}

// Scenario: A malformed digest is refused
func TestAMalformedDigestIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A malformed digest is refused",
		stage:      "0-bootstrap",
		file:       "console-bad-image.tftest.hcl",
		failingRun: "a_malformed_digest_is_refused",
		want:       []string{"console_image: the console image is named by its digest"},
	})
}

// Requirement: The console's identity reads only the client secret

// Scenario: The console reads its secret and nothing else
func TestTheConsoleReadsItsSecretAndNothingElse(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The console reads its secret and nothing else",
		stage: "0-bootstrap",
		file:  "console-reads-secret.tftest.hcl",
	})
}

// Requirement: Anyone may call the console

// Scenario: The console is public
func TestTheConsoleIsPublic(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The console is public",
		stage: "0-bootstrap",
		file:  "console-public.tftest.hcl",
	})
}

// Requirement: Stage 0's read-write identity can deploy the console

// Scenario: The bootstrap read-write identity can deploy the console
func TestTheBootstrapReadWriteIdentityCanDeployTheConsole(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The bootstrap read-write identity can deploy the console",
		stage: "0-bootstrap",
		file:  "bootstrap-rw-deploys-console.tftest.hcl",
	})
}
