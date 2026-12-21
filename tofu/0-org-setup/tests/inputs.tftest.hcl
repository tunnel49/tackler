# Stage 0's inputs are checked before anything is planned
# (openspec/changes/archive/2026-12-12-stage-0-access/design.md, Decision 3): each run gives one
# input a value of the wrong form. Mechanics, not a spec scenario; run by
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
    "2-workloads" = "t49-st2aaa"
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
  alert_email     = "alerts@example.com"
}

# Stand-in values (openspec/changes/archive/2026-12-12-stage-0-grants-by-reference/design.md, Decision 2): under
# mock_provider a computed attribute gets a random value, so the attributes a grant may take its
# member or object from are given the values the provider returns for the test inputs.
override_resource {
  target = google_service_account.tackler["bootstrap-ro"]
  values = {
    email = "tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["bootstrap-rw"]
  values = {
    email = "tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["resman-ro"]
  values = {
    email = "tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["resman-rw"]
  values = {
    email = "tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["project-factory-ro"]
  values = {
    email = "tackler-project-factory-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-project-factory-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["workloads-ro"]
  values = {
    email = "tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["project-factory-rw"]
  values = {
    email = "tackler-project-factory-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-project-factory-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["workloads-rw"]
  values = {
    email = "tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
# FAST's IaC accounts (google_service_account.iac): one stand-in for all six, of the provider's
# form; a file that checks their grants gives each its own.
override_resource {
  target = google_service_account.iac
  values = {
    email = "iac@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_kms_crypto_key.state["bootstrap"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st0aaa" }
}
override_resource {
  target = google_kms_crypto_key.state["resman"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st1aaa" }
}
override_resource {
  target = google_kms_crypto_key.state["project-factory"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-stpfaa" }
}
override_resource {
  target = google_kms_crypto_key.state["workloads"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st2aaa" }
}
override_resource {
  target = google_kms_crypto_key.app["readonly"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-apprdo" }
}
override_resource {
  target = google_kms_crypto_key.app["repos"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-apprep" }
}
override_resource {
  target = google_kms_crypto_key.app["labels"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-applab" }
}
override_resource {
  target = google_kms_crypto_key.app["planning"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-applan" }
}
override_resource {
  target = google_kms_key_ring.tackler
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa" }
}
override_resource {
  target = google_project_iam_custom_role.import_jobs
  values = { name = "projects/t49-seedaa/roles/tacklerImportJobs" }
}
override_resource {
  target = google_project_iam_custom_role.key_importer
  values = { name = "projects/t49-seedaa/roles/tacklerKeyImporter" }
}
override_resource {
  target = google_logging_organization_sink.audit
  values = { writer_identity = "serviceAccount:service-org-100000000001@gcp-sa-logging.iam.gserviceaccount.com" }
}
override_resource {
  target = google_service_account.web
  values = {
    email = "tackler-web@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-web@t49-seedaa.iam.gserviceaccount.com"
  }
}

run "valid_inputs_are_accepted" {
  command = plan
}

run "seed_project_not_opaque" {
  command = plan
  variables {
    seed_project = "tackler-seed"
  }
  expect_failures = [var.seed_project]
}

run "seed_project_number_not_digits" {
  command = plan
  variables {
    seed_project_number = "12345678901a"
  }
  expect_failures = [var.seed_project_number]
}

run "state_bucket_not_opaque" {
  command = plan
  variables {
    state_bucket = "tackler-state"
  }
  expect_failures = [var.state_bucket]
}

run "key_ring_in_another_project" {
  command = plan
  variables {
    kms_key_ring = "projects/t49-otherr/locations/europe-north1/keyRings/t49-ringaa"
  }
  expect_failures = [var.kms_key_ring]
}

run "key_ring_in_another_location" {
  command = plan
  variables {
    kms_key_ring = "projects/t49-seedaa/locations/europe-west1/keyRings/t49-ringaa"
  }
  expect_failures = [var.kms_key_ring]
}

run "key_ring_name_not_opaque" {
  command = plan
  variables {
    kms_key_ring = "projects/t49-seedaa/locations/europe-north1/keyRings/tackler"
  }
  expect_failures = [var.kms_key_ring]
}

run "state_keys_missing_stage_0" {
  command = plan
  variables {
    state_keys = { "1-resman" = "t49-st1aaa", "2-workloads" = "t49-st2aaa" }
  }
  expect_failures = [var.state_keys]
}

run "state_keys_unknown_stage" {
  command = plan
  variables {
    state_keys = { "0-org-setup" = "t49-st0aaa", "1-resman" = "t49-st1aaa", "2-workloads" = "t49-st2aaa", "3-extra" = "t49-st3aaa" }
  }
  expect_failures = [var.state_keys]
}

run "app_key_name_not_opaque" {
  command = plan
  variables {
    app_keys = { readonly = "readonly-app", repos = "t49-apprep", labels = "t49-applab", planning = "t49-applan" }
  }
  expect_failures = [var.app_keys]
}

run "app_keys_missing_an_app" {
  command = plan
  variables {
    app_keys = { readonly = "t49-apprdo", repos = "t49-apprep", labels = "t49-applab" }
  }
  expect_failures = [var.app_keys]
}


run "repo_id_not_digits" {
  command = plan
  variables {
    repo_id = "R_1001"
  }
  expect_failures = [var.repo_id]
}

run "owner_id_not_digits" {
  command = plan
  variables {
    owner_id = "tunnel49"
  }
  expect_failures = [var.owner_id]
}

run "org_id_with_prefix" {
  command = plan
  variables {
    org_id = "organizations/100000000001"
  }
  expect_failures = [var.org_id]
}

run "billing_account_lowercase" {
  command = plan
  variables {
    billing_account = "aaaaaa-bbbbbb-cccccc"
  }
  expect_failures = [var.billing_account]
}
