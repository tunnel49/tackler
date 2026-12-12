# Scenario: Objects are marked as stage 0's
# (specs/stage-code/spec.md in openspec/changes/stage-0-access/.)
# Under mock_provider the provider's default_labels don't reach the planned objects, so the Go
# test also reads the stage's provider block; this file checks the labels each object sets.

mock_provider "google" {}

# The test inputs (design.md, Decision 1).
variables {
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  state_bucket        = "t49-tackler-state-aaaaaa"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  state_keys          = {
    "0-bootstrap" = "t49-st0aaa"
    "1-resman"    = "t49-st1aaa"
    "2-workloads" = "t49-st2aaa"
  }
  app_keys            = {
    readonly = "t49-apprdo"
    repos    = "t49-apprep"
    labels   = "t49-applab"
    planning = "t49-applan"
  }
  repo                = "example/tackler"
  repo_id             = "1001"
  owner_id            = "2002"
  org_id              = "100000000001"
  billing_account     = "AAAAAA-BBBBBB-CCCCCC"
  units_folder        = "300000000003"
}

run "objects_are_marked_as_stage_0s" {
  command = plan

  assert {
    condition     = try(alltrue([for x in concat(values(google_kms_crypto_key.state), values(google_kms_crypto_key.app), [google_storage_bucket.state], values(google_secret_manager_secret.gandi)) : !contains(try(keys(x.labels), []), "tackler-root")]), false)
    error_message = "a planned object carries the label tackler-root"
  }
  assert {
    condition     = try(alltrue([for x in concat(values(google_kms_crypto_key.state), values(google_kms_crypto_key.app), [google_storage_bucket.state], values(google_secret_manager_secret.gandi)) : try(x.labels["managed-by"], "tackler") == "tackler" && try(x.labels["tackler-stage"], "0-bootstrap") == "0-bootstrap"]), false)
    error_message = "a planned object sets managed-by or tackler-stage to something other than tackler and 0-bootstrap"
  }
}
