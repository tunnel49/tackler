# Scenario: One instance at most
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

run "one_instance_at_most" {
  command = plan

  assert {
    condition     = try(google_cloud_run_v2_service.tackler.scaling[0].max_instance_count == 1, false)
    error_message = "the service's maximum instance count for all revisions together (scaling.max_instance_count) is not 1"
  }
  assert {
    condition     = try(google_cloud_run_v2_service.tackler.template[0].scaling[0].max_instance_count == 1, false)
    error_message = "the service's revision template's maximum instance count (template.scaling.max_instance_count) is not 1"
  }
}
