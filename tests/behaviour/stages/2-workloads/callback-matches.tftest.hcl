# Scenario: A manifest whose callback is the service's address
# (openspec/changes/archive/2026-12-13-signin-deploy-review-fixes/specs/signin-service/spec.md: the harness gives
# stage 2's copy a manifest whose only callback is
# https://tackler-123456789012.europe-north1.run.app/callback.)

mock_provider "github" {
  alias = "labels"
}

mock_provider "github" {
  alias = "repos"
}

mock_provider "google" {}

# The stage 2 test inputs (openspec/changes/signin-deploy/specs/signin-service/spec.md): owner
# tunnel49, the placeholder token none for every module, state bucket example-state, billing
# account 0A0A0A-1B1B1B-2C2C2C, seed project t49-seedaa (number 123456789012) and the image
# digest sha256: followed by 64 a.
variables {
  owner               = "tunnel49"
  token_labels        = "none"
  token_repos         = "none"
  state_bucket        = "example-state"
  billing_account     = "0A0A0A-1B1B1B-2C2C2C"
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  signin_image        = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
}

# The stand-in outputs/1-resman.json, handing on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
}

run "a_manifest_whose_callback_is_the_services_address" {
  command = plan

  assert {
    condition     = jsondecode(file("${path.module}/../../config/github/apps/signin.json")).callback_urls == ["https://tackler-123456789012.europe-north1.run.app/callback"]
    error_message = "the manifest under test does not name https://tackler-123456789012.europe-north1.run.app/callback as its only callback"
  }
  assert {
    condition     = google_cloud_run_v2_service.tackler.name == "tackler"
    error_message = "the sign-in service is not planned"
  }
}
