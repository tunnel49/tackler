# Scenario: The console reads its secret and nothing else
# (openspec/changes/archive/2026-12-13-console-sign-in/specs/stage-access/spec.md.)

mock_provider "google" {}

# The test inputs (openspec/changes/archive/2026-12-12-stage-0-access/design.md, Decision 1).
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
  alert_email         = "alerts@example.com"
  console_image       = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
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
  target = google_service_account.tackler["workloads-ro"]
  values = {
    email = "tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.tackler["workloads-rw"]
  values = {
    email = "tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com"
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
  target = google_project_iam_custom_role.key_lister
  values = { name = "projects/t49-seedaa/roles/tacklerKeyLister" }
}
override_resource {
  target = google_logging_organization_sink.audit
  values = { writer_identity = "serviceAccount:service-org-100000000001@gcp-sa-logging.iam.gserviceaccount.com" }
}

run "the_console_reads_its_secret_and_nothing_else" {
  command = plan

  assert {
    condition     = try(google_secret_manager_secret_iam_member.console_reader.member == "serviceAccount:tackler-console@t49-seedaa.iam.gserviceaccount.com" && google_secret_manager_secret_iam_member.console_reader.role == "roles/secretmanager.secretAccessor" && google_secret_manager_secret_iam_member.console_reader.secret_id == "console-github-client-secret" && google_secret_manager_secret_iam_member.console_reader.project == "t49-seedaa", false)
    error_message = "tackler-console may not read console-github-client-secret (google_secret_manager_secret_iam_member.console_reader)"
  }
  assert {
    condition = alltrue([for x in concat(
      [for k, g in google_service_account_iam_member.impersonate : g.member],
      [for k, g in google_kms_crypto_key_iam_member.state : g.member],
      [for k, g in google_kms_crypto_key_iam_member.app_sign : g.member],
      [for k, g in google_kms_crypto_key_iam_member.app_import : g.member],
      [for k, g in google_storage_bucket_iam_member.state : g.member],
      [for k, g in google_storage_bucket_iam_member.outputs : g.member],
      [for k, g in google_storage_bucket_iam_member.handed_on : g.member],
      [for k, g in google_kms_key_ring_iam_member.find_keys : g.member],
      [google_kms_key_ring_iam_member.app_import.member, google_kms_key_ring_iam_member.list_keys.member, google_service_account_iam_member.console_deployer.member],
      [for k, g in google_secret_manager_secret_iam_member.gandi : g.member],
      [for k, g in google_secret_manager_secret_iam_member.console_import : g.member],
      [for k, g in google_cloud_run_v2_service_iam_member.public : g.member],
      [for k, g in google_project_iam_member.stage : g.member],
      [for k, g in google_organization_iam_member.stage : g.member],
      [for k, g in google_folder_iam_member.stage : g.member],
      [for k, g in google_billing_account_iam_member.stage : g.member],
      [for k, g in google_organization_iam_member.groups : g.member],
      [for k, g in google_billing_account_iam_member.groups : g.member],
    ) : !strcontains(x, "tackler-console@")])
    error_message = "another planned grant names tackler-console"
  }
  assert {
    condition     = alltrue([for k, g in google_secret_manager_secret_iam_member.console_import : g.role != "roles/secretmanager.secretAccessor"])
    error_message = "another grant lets someone read the client secret's value"
  }
}
