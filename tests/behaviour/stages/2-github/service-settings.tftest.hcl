# Scenario: The service's settings
# (openspec/changes/signin-deploy/specs/signin-service/spec.md; the repository's config/gcp/org-setup/.)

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

run "the_services_settings" {
  command = plan

  assert {
    condition = try({ for e in google_cloud_run_v2_service.tackler.template[0].containers[0].env : e.name => e.value if !contains(["SIGNIN_MANIFEST", "APP_MANIFESTS", "KEYRING", "APP_KEYS", "APP_IMPORT_URL"], e.name) } == {
      APPROVER_GITHUB_ID = "97741965"
      GITHUB_ORG         = "tunnel49"
      SERVICE_URL        = "https://tackler-123456789012.europe-north1.run.app"
      SIGNIN_SECRET      = "projects/t49-seedaa/secrets/github-app-signin"
    } && length(google_cloud_run_v2_service.tackler.template[0].containers[0].env) == 9, false)
    error_message = "the service's container is not given exactly APPROVER_GITHUB_ID 97741965 (config/gcp/org-setup/cicd.yaml), GITHUB_ORG tunnel49, SERVICE_URL https://tackler-123456789012.europe-north1.run.app and SIGNIN_SECRET projects/t49-seedaa/secrets/github-app-signin, besides SIGNIN_MANIFEST, APP_MANIFESTS, KEYRING, APP_KEYS and APP_IMPORT_URL (scenarios \"The service is given the App's manifest\", \"The service is given the other Apps' manifests\" and \"The service is given the key ring, the App keys' labels and the import page\")"
  }
}
