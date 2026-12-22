# The seed project's APIs come first (openspec/changes/archive/2026-12-12-stage-0-declares-its-bootstrap/design.md,
# Decision 3): every resource in the seed project depends on google_project_service.seed, so a
# plan limited to that resource (as the first, targeted run is) turns the APIs on with it. A plan
# limited to one resource holds only it and what it depends on, so the assertion can't be
# evaluated when the APIs are not among them. Mechanics, not a spec scenario; run by
# tests/behaviour/stages/own_tests_test.go.

mock_provider "google" {}

variables {
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  state_bucket        = "t49-tackler-state-aaaaaa"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  state_keys = {
    "0-org-setup" = "t49-st0aaa"
    "1-resman"    = "t49-st1aaa"
    "2-github"    = "t49-st2aaa"
  }
  app_keys = {
    readonly = "t49-apprdo"
    repos    = "t49-apprep"
    labels   = "t49-applab"
    planning = "t49-applan"
  }
  repo            = "example/tackler"
  repo_id         = "1001"
  owner_id        = "2002"
  org_id          = "100000000001"
  billing_account = "AAAAAA-BBBBBB-CCCCCC"
}

run "google_iam_workload_identity_pool_github_waits_for_the_apis" {
  command = plan
  plan_options {
    target = [google_iam_workload_identity_pool.github]
  }
  assert {
    condition     = try(length(google_project_service.seed) == 14, false)
    error_message = "google_iam_workload_identity_pool.github doesn't depend on google_project_service.seed: a run limited to it would not turn the seed project's APIs on first"
  }
}

run "google_iam_workload_identity_pool_provider_tackler_waits_for_the_apis" {
  command = plan
  plan_options {
    target = [google_iam_workload_identity_pool_provider.tackler]
  }
  assert {
    condition     = try(length(google_project_service.seed) == 14, false)
    error_message = "google_iam_workload_identity_pool_provider.tackler doesn't depend on google_project_service.seed: a run limited to it would not turn the seed project's APIs on first"
  }
}

run "google_kms_key_ring_tackler_waits_for_the_apis" {
  command = plan
  plan_options {
    target = [google_kms_key_ring.tackler]
  }
  assert {
    condition     = try(length(google_project_service.seed) == 14, false)
    error_message = "google_kms_key_ring.tackler doesn't depend on google_project_service.seed: a run limited to it would not turn the seed project's APIs on first"
  }
}

run "google_kms_crypto_key_state_waits_for_the_apis" {
  command = plan
  plan_options {
    target = [google_kms_crypto_key.state]
  }
  assert {
    condition     = try(length(google_project_service.seed) == 14, false)
    error_message = "google_kms_crypto_key.state doesn't depend on google_project_service.seed: a run limited to it would not turn the seed project's APIs on first"
  }
}

run "google_kms_crypto_key_app_waits_for_the_apis" {
  command = plan
  plan_options {
    target = [google_kms_crypto_key.app]
  }
  assert {
    condition     = try(length(google_project_service.seed) == 14, false)
    error_message = "google_kms_crypto_key.app doesn't depend on google_project_service.seed: a run limited to it would not turn the seed project's APIs on first"
  }
}

run "google_storage_bucket_state_waits_for_the_apis" {
  command = plan
  plan_options {
    target = [google_storage_bucket.state]
  }
  assert {
    condition     = try(length(google_project_service.seed) == 14, false)
    error_message = "google_storage_bucket.state doesn't depend on google_project_service.seed: a run limited to it would not turn the seed project's APIs on first"
  }
}

run "google_secret_manager_secret_gandi_waits_for_the_apis" {
  command = plan
  plan_options {
    target = [google_secret_manager_secret.gandi]
  }
  assert {
    condition     = try(length(google_project_service.seed) == 14, false)
    error_message = "google_secret_manager_secret.gandi doesn't depend on google_project_service.seed: a run limited to it would not turn the seed project's APIs on first"
  }
}

run "google_service_account_tackler_waits_for_the_apis" {
  command = plan
  plan_options {
    target = [google_service_account.tackler]
  }
  assert {
    condition     = try(length(google_project_service.seed) == 14, false)
    error_message = "google_service_account.tackler doesn't depend on google_project_service.seed: a run limited to it would not turn the seed project's APIs on first"
  }
}

run "google_project_iam_custom_role_key_importer_waits_for_the_apis" {
  command = plan
  plan_options {
    target = [google_project_iam_custom_role.key_importer]
  }
  assert {
    condition     = try(length(google_project_service.seed) == 14, false)
    error_message = "google_project_iam_custom_role.key_importer doesn't depend on google_project_service.seed: a run limited to it would not turn the seed project's APIs on first"
  }
}

run "google_project_iam_custom_role_import_jobs_waits_for_the_apis" {
  command = plan
  plan_options {
    target = [google_project_iam_custom_role.import_jobs]
  }
  assert {
    condition     = try(length(google_project_service.seed) == 14, false)
    error_message = "google_project_iam_custom_role.import_jobs doesn't depend on google_project_service.seed: a run limited to it would not turn the seed project's APIs on first"
  }
}

run "google_project_iam_custom_role_key_lister_waits_for_the_apis" {
  command = plan
  plan_options {
    target = [google_project_iam_custom_role.key_lister]
  }
  assert {
    condition     = try(length(google_project_service.seed) == 14, false)
    error_message = "google_project_iam_custom_role.key_lister doesn't depend on google_project_service.seed: a run limited to it would not turn the seed project's APIs on first"
  }
}
