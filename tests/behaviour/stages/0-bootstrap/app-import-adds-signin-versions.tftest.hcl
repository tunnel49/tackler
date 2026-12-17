# Scenario: Approved app-import runs add versions to the sign-in secret and read none
# (openspec/changes/signin-app-secret/specs/stage-access/spec.md: every grant resource of
# design.md Decision 6 is read, and those on github-app-signin are exactly one. The organization
# baseline's grants, on the organization, the billing account and the logs project, are left out:
# none is on a secret, and the logs project's ID is unknown until applied.)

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
  alert_email         = "alerts@example.com"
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
  target = google_project_iam_custom_role.key_lister
  values = { name = "projects/t49-seedaa/roles/tacklerKeyLister" }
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

run "approved_app_import_runs_add_versions_to_the_sign_in_secret_and_read_none" {
  command = plan

  assert {
    condition = try([for x in concat(
      [for k, g in google_service_account_iam_member.impersonate : { member = g.member, role = g.role, on = g.service_account_id }],
      [for k, g in google_kms_crypto_key_iam_member.state : { member = g.member, role = g.role, on = g.crypto_key_id }],
      [for k, g in google_kms_crypto_key_iam_member.app_sign : { member = g.member, role = g.role, on = g.crypto_key_id }],
      [for k, g in google_kms_crypto_key_iam_member.app_import : { member = g.member, role = g.role, on = g.crypto_key_id }],
      [for k, g in google_storage_bucket_iam_member.state : { member = g.member, role = g.role, on = trimprefix(g.bucket, "b/") }],
      [for k, g in google_storage_bucket_iam_member.outputs : { member = g.member, role = g.role, on = trimprefix(g.bucket, "b/") }],
      [for k, g in google_storage_bucket_iam_member.handed_on : { member = g.member, role = g.role, on = trimprefix(g.bucket, "b/") }],
      [for k, g in google_kms_key_ring_iam_member.find_keys : { member = g.member, role = g.role, on = g.key_ring_id }],
      [{ member = google_kms_key_ring_iam_member.app_import.member, role = google_kms_key_ring_iam_member.app_import.role, on = google_kms_key_ring_iam_member.app_import.key_ring_id }],
      [{ member = google_kms_key_ring_iam_member.list_keys.member, role = google_kms_key_ring_iam_member.list_keys.role, on = google_kms_key_ring_iam_member.list_keys.key_ring_id }],
      [for k, g in google_secret_manager_secret_iam_member.gandi : { member = g.member, role = g.role, on = strcontains(g.secret_id, "/secrets/") ? g.secret_id : "projects/${g.project}/secrets/${g.secret_id}" }],
      [for g in [google_secret_manager_secret_iam_member.signin] : { member = g.member, role = g.role, on = strcontains(g.secret_id, "/secrets/") ? g.secret_id : "projects/${g.project}/secrets/${g.secret_id}" }],
      [for k, g in google_project_iam_member.stage : { member = g.member, role = g.role, on = "projects/${trimprefix(g.project, "projects/")}" }],
      [for k, g in google_organization_iam_member.stage : { member = g.member, role = g.role, on = "organizations/${trimprefix(g.org_id, "organizations/")}" }],
      [for k, g in google_folder_iam_member.stage : { member = g.member, role = g.role, on = "folders/${trimprefix(g.folder, "folders/")}" }],
      [for k, g in google_billing_account_iam_member.stage : { member = g.member, role = g.role, on = "billingAccounts/${trimprefix(g.billing_account_id, "billingAccounts/")}" }],
      ) : { member = x.member, role = x.role } if x.on == "projects/t49-seedaa/secrets/github-app-signin"] == [{
      member = "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:app-import"
      role   = "roles/secretmanager.secretVersionAdder"
    }], false)
    error_message = "the grants on github-app-signin are not exactly one, of roles/secretmanager.secretVersionAdder to approved app-import runs"
  }
}
