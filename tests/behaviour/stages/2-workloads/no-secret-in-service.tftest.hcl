# Scenario: No secret reaches the service's configuration
# (openspec/changes/signin-deploy/specs/signin-service/spec.md.)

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

run "no_secret_reaches_the_services_configuration" {
  command = plan

  assert {
    condition     = try(length(google_cloud_run_v2_service.tackler.template[0].containers) > 0 && alltrue([for c in google_cloud_run_v2_service.tackler.template[0].containers : length(c.env) > 0 && alltrue([for e in c.env : length(e.value_source) == 0])]), false)
    error_message = "a setting of the service's container takes its value from a secret (env.value_source), or the check read no setting"
  }
  assert {
    condition     = try(length(google_cloud_run_v2_service.tackler.template[0].volumes) == 0 && alltrue([for c in google_cloud_run_v2_service.tackler.template[0].containers : length(c.volume_mounts) == 0]), false)
    error_message = "the service mounts a volume"
  }
}
