# Scenario: The invoker check is off and ingress is open
# (openspec/changes/signin-deploy/specs/signin-service/spec.md.)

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

run "the_invoker_check_is_off_and_ingress_is_open" {
  command = plan

  assert {
    condition     = try(google_cloud_run_v2_service.tackler.invoker_iam_disabled == true, false)
    error_message = "the service's invoker IAM check is not disabled (invoker_iam_disabled)"
  }
  assert {
    condition     = try(google_cloud_run_v2_service.tackler.ingress == "INGRESS_TRAFFIC_ALL", false)
    error_message = "the service does not take traffic from all sources (ingress INGRESS_TRAFFIC_ALL)"
  }
}
