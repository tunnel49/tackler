# Scenario: The service lets nobody in
# (openspec/specs/signin-service/spec.md.)

mock_provider "github" {
  alias = "labels"
}

mock_provider "github" {
  alias = "repos"
}

mock_provider "github" {
  alias = "planning"
}

mock_provider "google" {}

# The stage 2 test inputs (openspec/changes/signin-deploy/specs/signin-service/spec.md): owner
# tunnel49, the placeholder token none for every module, seed project t49-seedaa (number
# 123456789012) and the image digest sha256: followed by 64 a.
variables {
  owner               = "tunnel49"
  token_labels        = "none"
  token_repos         = "none"
  token_planning      = "none"
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  signin_image        = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
}

run "the_service_is_switched_off" {
  command = plan

  assert {
    condition     = try(google_cloud_run_v2_service.tackler.invoker_iam_disabled == false, false)
    error_message = "Google doesn't ask the service's callers for a login (invoker_iam_disabled is not false)"
  }
  assert {
    condition     = try(google_cloud_run_v2_service.tackler.ingress == "INGRESS_TRAFFIC_INTERNAL_ONLY", false)
    error_message = "the service takes calls from the internet (ingress is not INGRESS_TRAFFIC_INTERNAL_ONLY)"
  }
}
