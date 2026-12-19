# Grants follow the resources they name (openspec/changes/archive/2026-12-12-stage-0-grants-by-reference/design.md,
# Decisions 1 and 3): the referenced attributes are given stand-in values no input could build,
# and each grant must carry them. The scenario tests can't tell a reference from a string built
# from the inputs, since their stand-ins have the provider's real form. Mechanics, not a spec
# scenario; run by tests/behaviour/stages/own_tests_test.go.

mock_provider "google" {}

variables {
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  state_bucket        = "t49-tackler-state-aaaaaa"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  state_keys = {
    "0-bootstrap" = "t49-st0aaa"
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

# Stand-ins no input could build.
override_resource {
  target = google_service_account.tackler["bootstrap-ro"]
  values = {
    email = "stand-in-bootstrap-ro@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-bootstrap-ro@example.invalid"
  }
}
override_resource {
  target = google_service_account.tackler["bootstrap-rw"]
  values = {
    email = "stand-in-bootstrap-rw@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-bootstrap-rw@example.invalid"
  }
}
override_resource {
  target = google_service_account.tackler["resman-ro"]
  values = {
    email = "stand-in-resman-ro@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-resman-ro@example.invalid"
  }
}
override_resource {
  target = google_service_account.tackler["resman-rw"]
  values = {
    email = "stand-in-resman-rw@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-resman-rw@example.invalid"
  }
}
override_resource {
  target = google_service_account.tackler["project-factory-ro"]
  values = {
    email = "stand-in-project-factory-ro@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-project-factory-ro@example.invalid"
  }
}
override_resource {
  target = google_service_account.tackler["workloads-ro"]
  values = {
    email = "stand-in-workloads-ro@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-workloads-ro@example.invalid"
  }
}
override_resource {
  target = google_service_account.tackler["project-factory-rw"]
  values = {
    email = "stand-in-project-factory-rw@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-project-factory-rw@example.invalid"
  }
}
override_resource {
  target = google_service_account.tackler["workloads-rw"]
  values = {
    email = "stand-in-workloads-rw@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-workloads-rw@example.invalid"
  }
}
override_resource {
  target = google_service_account.iac["iac-org-ro"]
  values = {
    email = "stand-in-iac-org-ro@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-iac-org-ro@example.invalid"
  }
}
override_resource {
  target = google_service_account.iac["iac-org-rw"]
  values = {
    email = "stand-in-iac-org-rw@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-iac-org-rw@example.invalid"
  }
}
override_resource {
  target = google_service_account.iac["iac-pf-ro"]
  values = {
    email = "stand-in-iac-pf-ro@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-iac-pf-ro@example.invalid"
  }
}
override_resource {
  target = google_service_account.iac["iac-pf-rw"]
  values = {
    email = "stand-in-iac-pf-rw@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-iac-pf-rw@example.invalid"
  }
}
override_resource {
  target = google_service_account.iac["iac-github-ro"]
  values = {
    email = "stand-in-iac-github-ro@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-iac-github-ro@example.invalid"
  }
}
override_resource {
  target = google_service_account.iac["iac-github-rw"]
  values = {
    email = "stand-in-iac-github-rw@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-iac-github-rw@example.invalid"
  }
}
override_resource {
  target = google_kms_crypto_key.state["bootstrap"]
  values = { id = "stand-in/cryptoKeys/state-bootstrap" }
}
override_resource {
  target = google_kms_crypto_key.state["resman"]
  values = { id = "stand-in/cryptoKeys/state-resman" }
}
override_resource {
  target = google_kms_crypto_key.state["project-factory"]
  values = { id = "stand-in/cryptoKeys/state-project-factory" }
}
override_resource {
  target = google_kms_crypto_key.state["workloads"]
  values = { id = "stand-in/cryptoKeys/state-workloads" }
}
override_resource {
  target = google_kms_crypto_key.app["readonly"]
  values = { id = "stand-in/cryptoKeys/app-readonly" }
}
override_resource {
  target = google_kms_crypto_key.app["repos"]
  values = { id = "stand-in/cryptoKeys/app-repos" }
}
override_resource {
  target = google_kms_crypto_key.app["labels"]
  values = { id = "stand-in/cryptoKeys/app-labels" }
}
override_resource {
  target = google_kms_crypto_key.app["planning"]
  values = { id = "stand-in/cryptoKeys/app-planning" }
}
override_resource {
  target = google_kms_key_ring.tackler
  values = { id = "stand-in/keyRings/tackler" }
}
override_resource {
  target = google_project_iam_custom_role.import_jobs
  values = { name = "stand-in/roles/import-jobs" }
}
override_resource {
  target = google_project_iam_custom_role.key_importer
  values = { name = "stand-in/roles/key-importer" }
}
override_resource {
  target = google_folder.units
  values = { name = "stand-in/folders/units" }
}
override_resource {
  target = google_logging_organization_sink.audit
  values = { writer_identity = "serviceAccount:service-org-100000000001@gcp-sa-logging.iam.gserviceaccount.com" }
}
override_resource {
  target = google_service_account.web
  values = {
    email = "stand-in-web@example.invalid"
    name  = "projects/stand-in/serviceAccounts/stand-in-web@example.invalid"
  }
}

run "service_accounts_are_impersonated_by_name" {
  command = plan

  assert {
    condition     = length(google_service_account_iam_member.impersonate) == 14 && alltrue([for k, g in google_service_account_iam_member.impersonate : g.service_account_id == "projects/stand-in/serviceAccounts/stand-in-${k}@example.invalid"])
    error_message = "impersonate doesn't take the service account from google_service_account.tackler[k].name or google_service_account.iac[k].name"
  }
}

run "state_keys_are_granted_by_reference" {
  command = plan

  assert {
    condition = length(google_kms_crypto_key_iam_member.state) == 14 && alltrue([
      for k, g in google_kms_crypto_key_iam_member.state :
      g.member == "serviceAccount:stand-in-${k}@example.invalid" && g.crypto_key_id == "stand-in/cryptoKeys/state-${lookup({ iac-org = "bootstrap", iac-pf = "project-factory", iac-github = "workloads" }, trimsuffix(trimsuffix(k, "-ro"), "-rw"), trimsuffix(trimsuffix(k, "-ro"), "-rw"))}"
    ])
    error_message = "a state key grant doesn't take its member from google_service_account.tackler[k].email (or .iac[k]) or its key from google_kms_crypto_key.state[<stage>].id"
  }
}

run "app_keys_are_granted_by_reference" {
  command = plan

  assert {
    condition     = length(google_kms_crypto_key_iam_member.app_sign) == 4 && alltrue([for k, g in google_kms_crypto_key_iam_member.app_sign : g.crypto_key_id == "stand-in/cryptoKeys/app-${k}"])
    error_message = "app_sign doesn't take its key from google_kms_crypto_key.app[role].id"
  }
  assert {
    condition     = length(google_kms_crypto_key_iam_member.app_import) == 4 && alltrue([for k, g in google_kms_crypto_key_iam_member.app_import : g.crypto_key_id == "stand-in/cryptoKeys/app-${k}" && g.role == "stand-in/roles/key-importer"])
    error_message = "app_import (key) doesn't take its key from google_kms_crypto_key.app[role].id or its role from google_project_iam_custom_role.key_importer.name"
  }
}

run "the_key_ring_is_granted_by_reference" {
  command = plan

  assert {
    condition     = length(google_kms_key_ring_iam_member.find_keys) == 2 && alltrue([for g in google_kms_key_ring_iam_member.find_keys : g.key_ring_id == "stand-in/keyRings/tackler"])
    error_message = "find_keys doesn't take the ring from google_kms_key_ring.tackler.id"
  }
  assert {
    condition     = google_kms_key_ring_iam_member.app_import.key_ring_id == "stand-in/keyRings/tackler" && google_kms_key_ring_iam_member.app_import.role == "stand-in/roles/import-jobs"
    error_message = "app_import (ring) doesn't take the ring from google_kms_key_ring.tackler.id or its role from google_project_iam_custom_role.import_jobs.name"
  }
}

run "state_bucket_grants_name_the_account_by_reference" {
  command = plan

  assert {
    condition     = length(google_storage_bucket_iam_member.state) == 8 && alltrue([for k, g in google_storage_bucket_iam_member.state : g.member == "serviceAccount:stand-in-${k}@example.invalid"])
    error_message = "a state bucket grant (state) doesn't take its member from google_service_account.tackler[k].email"
  }
  assert {
    condition     = length(google_storage_bucket_iam_member.outputs) == 4 && alltrue([for k, g in google_storage_bucket_iam_member.outputs : g.member == "serviceAccount:stand-in-${k}@example.invalid"])
    error_message = "a state bucket grant (outputs) doesn't take its member from google_service_account.tackler[k].email or google_service_account.iac[k].email"
  }
}

run "configured_roles_name_the_account_by_reference" {
  command = plan

  assert {
    condition = alltrue([for k, g in merge(
      google_project_iam_member.stage,
      google_organization_iam_member.stage,
      google_folder_iam_member.stage,
      google_billing_account_iam_member.stage,
    ) : g.member == "serviceAccount:stand-in-${split(" ", k)[0]}@example.invalid"])
    error_message = "a configured role (config/gcp/org-setup/, stages:) doesn't take its member from google_service_account.tackler[identity].email"
  }
  assert {
    condition     = length(google_project_iam_member.stage) > 0 && length(google_organization_iam_member.stage) > 0 && length(google_folder_iam_member.stage) > 0 && length(google_billing_account_iam_member.stage) > 0
    error_message = "config/gcp/org-setup/ has no role in one of the four scopes, so this test checks nothing there"
  }
}

# The units folder stage 0 makes (openspec/changes/archive/2026-12-12-stage-0-declares-its-bootstrap/design.md,
# Decision 4): its configured roles are granted on google_folder.units.name.
run "units_folder_is_granted_by_reference" {
  command = plan

  assert {
    condition     = length(google_folder_iam_member.stage) > 0 && alltrue([for g in google_folder_iam_member.stage : g.folder == "stand-in/folders/units"])
    error_message = "a configured role on the units folder doesn't take the folder from google_folder.units.name"
  }
}
