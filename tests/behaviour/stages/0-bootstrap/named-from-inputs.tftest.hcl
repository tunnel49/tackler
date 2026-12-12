# Scenario: Keys, ring, bucket and project come from the inputs
# (specs/stage-code/spec.md in openspec/changes/stage-0-access/.)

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

run "kept_objects_are_named_from_the_inputs" {
  command = plan

  assert {
    condition     = try(google_kms_key_ring.tackler.name == "t49-ringaa" && google_kms_key_ring.tackler.location == "europe-north1" && google_kms_key_ring.tackler.project == "t49-seedaa", false)
    error_message = "the key ring is not t49-ringaa in europe-north1 of t49-seedaa (from kms_key_ring)"
  }
  assert {
    condition     = try(tomap({ for k in google_kms_crypto_key.state : k.name => lookup(k.labels, "tackler-role", "") }) == tomap({ "t49-st0aaa" = "state-0-bootstrap", "t49-st1aaa" = "state-1-resman", "t49-st2aaa" = "state-2-workloads" }), false)
    error_message = "the state keys are not t49-st0aaa, t49-st1aaa and t49-st2aaa, labelled tackler-role=state-<stage directory>"
  }
  assert {
    condition     = try(tomap({ for k in google_kms_crypto_key.app : k.name => lookup(k.labels, "tackler-role", "") }) == tomap({ "t49-apprdo" = "app-readonly", "t49-apprep" = "app-repos", "t49-applab" = "app-labels", "t49-applan" = "app-planning" }), false)
    error_message = "the App keys are not t49-apprdo, t49-apprep, t49-applab and t49-applan, labelled tackler-role=app-<role>"
  }
  assert {
    condition     = try(alltrue([for k in concat(values(google_kms_crypto_key.state), values(google_kms_crypto_key.app)) : k.key_ring == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"]), false)
    error_message = "a key is not in the key ring the inputs name"
  }
  assert {
    condition     = try(google_storage_bucket.state.name == "t49-tackler-state-aaaaaa" && lookup(google_storage_bucket.state.labels, "tackler-role", "") == "state" && google_storage_bucket.state.project == "t49-seedaa", false)
    error_message = "the bucket is not t49-tackler-state-aaaaaa in t49-seedaa, labelled tackler-role=state"
  }
  assert {
    condition     = try(alltrue([for p in concat([for x in google_service_account.tackler : x.project], [for x in google_secret_manager_secret.gandi : x.project], [google_iam_workload_identity_pool.github.project, google_iam_workload_identity_pool_provider.tackler.project]) : trimprefix(p, "projects/") == "t49-seedaa"]), false)
    error_message = "an account, secret, the identity pool or its provider is not in the seed project t49-seedaa"
  }
}
