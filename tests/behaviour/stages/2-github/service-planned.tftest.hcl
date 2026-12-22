# Scenario: The service is planned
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

run "the_service_is_planned" {
  command = plan

  assert {
    condition     = try(google_cloud_run_v2_service.tackler.name == "tackler" && google_cloud_run_v2_service.tackler.project == "t49-seedaa" && google_cloud_run_v2_service.tackler.location == "europe-north1", false)
    error_message = "no Cloud Run service tackler is planned in project t49-seedaa, location europe-north1 (google_cloud_run_v2_service.tackler)"
  }
  assert {
    condition     = try([for c in google_cloud_run_v2_service.tackler.template[0].containers : c.image] == ["europe-north1-docker.pkg.dev/t49-seedaa/tackler/signin@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"], false)
    error_message = "the service does not run one container from europe-north1-docker.pkg.dev/t49-seedaa/tackler/signin@ the digest it is given"
  }
  assert {
    condition     = try(google_cloud_run_v2_service.tackler.template[0].service_account == "tackler-web@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the service does not run as tackler-web@t49-seedaa.iam.gserviceaccount.com"
  }
}
