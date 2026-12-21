# Scenario: A FAST account holds nothing else
# (openspec/specs/stage-access/spec.md.) With the repository's
# configuration: a read-write account's configured roles (the stage grants keyed by it) are its
# stages'; which ones is checked with test configurations (iac-*-configured-roles.tftest.hcl). Every grant resource of stage 0 (design.md Decision 6's
# addresses, tests/behaviour/stages/code_test.go) is read, with the repository's configuration;
# only a grant on a service account has one as its object.

mock_provider "google" {}

# The test inputs (openspec/changes/archive/2026-12-12-stage-0-access/design.md, Decision 1).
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
# FAST's IaC accounts, each its own stand-in (this file checks their grants).
override_resource {
  target = google_service_account.iac["iac-org-ro"]
  values = {
    email = "iac-org-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-org-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.iac["iac-org-rw"]
  values = {
    email = "iac-org-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-org-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.iac["iac-pf-ro"]
  values = {
    email = "iac-pf-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-pf-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.iac["iac-pf-rw"]
  values = {
    email = "iac-pf-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-pf-rw@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.iac["iac-github-ro"]
  values = {
    email = "iac-github-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-github-ro@t49-seedaa.iam.gserviceaccount.com"
  }
}
override_resource {
  target = google_service_account.iac["iac-github-rw"]
  values = {
    email = "iac-github-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-github-rw@t49-seedaa.iam.gserviceaccount.com"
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
run "a_fast_account_holds_nothing_else" {
  command = plan

  assert {
    condition = toset([for x in concat(
      [for g in [google_service_account_iam_member.act_as_web] : { address = "google_service_account_iam_member.act_as_web", member = g.member, on = g.service_account_id }],
      [for k, g in google_service_account_iam_member.impersonate : { address = "google_service_account_iam_member.impersonate[${k}]", member = g.member, on = g.service_account_id }],
      [for k, g in google_kms_crypto_key_iam_member.state : { address = "google_kms_crypto_key_iam_member.state[${k}]", member = g.member, on = "" }],
      [for k, g in google_kms_crypto_key_iam_member.app_sign : { address = "google_kms_crypto_key_iam_member.app_sign[${k}]", member = g.member, on = "" }],
      [for k, g in google_kms_crypto_key_iam_member.app_import : { address = "google_kms_crypto_key_iam_member.app_import[${k}]", member = g.member, on = "" }],
      [for k, g in google_storage_bucket_iam_member.state : { address = "google_storage_bucket_iam_member.state[${k}]", member = g.member, on = "" }],
      [for k, g in google_storage_bucket_iam_member.outputs : { address = "google_storage_bucket_iam_member.outputs[${k}]", member = g.member, on = "" }],
      [for k, g in google_storage_bucket_iam_member.handed_on : { address = "google_storage_bucket_iam_member.handed_on[${k}]", member = g.member, on = "" }],
      [for k, g in google_storage_bucket_iam_member.iac : { address = "google_storage_bucket_iam_member.iac[${k}]", member = g.member, on = "" }],
      [for k, g in google_storage_managed_folder_iam_member.iac : { address = "google_storage_managed_folder_iam_member.iac[${k}]", member = g.member, on = "" }],
      [for k, g in google_kms_key_ring_iam_member.find_keys : { address = "google_kms_key_ring_iam_member.find_keys[${k}]", member = g.member, on = "" }],
      [for g in [google_kms_key_ring_iam_member.app_import] : { address = "google_kms_key_ring_iam_member.app_import", member = g.member, on = "" }],
      [for g in [google_kms_key_ring_iam_member.list_keys] : { address = "google_kms_key_ring_iam_member.list_keys", member = g.member, on = "" }],
      [for g in [google_kms_key_ring_iam_member.web_list_keys] : { address = "google_kms_key_ring_iam_member.web_list_keys", member = g.member, on = "" }],
      [for k, g in google_secret_manager_secret_iam_member.gandi : { address = "google_secret_manager_secret_iam_member.gandi[${k}]", member = g.member, on = "" }],
      [for g in [google_secret_manager_secret_iam_member.signin] : { address = "google_secret_manager_secret_iam_member.signin", member = g.member, on = "" }],
      [for g in [google_secret_manager_secret_iam_member.web] : { address = "google_secret_manager_secret_iam_member.web", member = g.member, on = "" }],
      [for g in [google_artifact_registry_repository_iam_member.push] : { address = "google_artifact_registry_repository_iam_member.push", member = g.member, on = "" }],
      [for k, g in google_project_iam_member.stage : { address = "google_project_iam_member.stage[${k}]", member = g.member, on = "" }],
      [for g in [google_project_iam_member.run_deployer] : { address = "google_project_iam_member.run_deployer", member = g.member, on = "" }],
      [for g in [google_project_iam_member.run_lister] : { address = "google_project_iam_member.run_lister", member = g.member, on = "" }],
      [for g in [google_project_iam_member.audit_sink] : { address = "google_project_iam_member.audit_sink", member = g.member, on = "" }],
      [for g in [google_project_iam_member.project_updater] : { address = "google_project_iam_member.project_updater", member = g.member, on = "" }],
      [for g in [google_project_iam_member.iac_org_seed_updater] : { address = "google_project_iam_member.iac_org_seed_updater", member = g.member, on = "" }],
      [for g in [google_project_iam_member.iac_org_logs_updater] : { address = "google_project_iam_member.iac_org_logs_updater", member = g.member, on = "" }],
      [for g in [google_project_iam_member.iac_org_logs_role_viewer] : { address = "google_project_iam_member.iac_org_logs_role_viewer", member = g.member, on = "" }],
      [for k, g in google_project_iam_member.bucket_lister : { address = "google_project_iam_member.bucket_lister[${k}]", member = g.member, on = "" }],
      [for k, g in google_organization_iam_member.stage : { address = "google_organization_iam_member.stage[${k}]", member = g.member, on = "" }],
      [for k, g in google_organization_iam_member.groups : { address = "google_organization_iam_member.groups[${k}]", member = g.member, on = "" }],
      [for k, g in google_folder_iam_member.stage : { address = "google_folder_iam_member.stage[${k}]", member = g.member, on = "" }],
      [for k, g in google_billing_account_iam_member.stage : { address = "google_billing_account_iam_member.stage[${k}]", member = g.member, on = "" }],
      [for k, g in google_billing_account_iam_member.groups : { address = "google_billing_account_iam_member.groups[${k}]", member = g.member, on = "" }],
    ) : x.address if(strcontains(x.member, "serviceAccount:iac-") || strcontains(x.on, "/serviceAccounts/iac-")) && !can(regex("^google_(project|organization|folder|billing_account)_iam_member\\.stage\\[iac-(org|pf|github)-rw ", x.address))]) == toset(["google_service_account_iam_member.impersonate[iac-org-ro]", "google_kms_crypto_key_iam_member.state[iac-org-ro]", "google_service_account_iam_member.impersonate[iac-org-rw]", "google_kms_crypto_key_iam_member.state[iac-org-rw]", "google_service_account_iam_member.impersonate[iac-pf-ro]", "google_kms_crypto_key_iam_member.state[iac-pf-ro]", "google_service_account_iam_member.impersonate[iac-pf-rw]", "google_kms_crypto_key_iam_member.state[iac-pf-rw]", "google_service_account_iam_member.impersonate[iac-github-ro]", "google_kms_crypto_key_iam_member.state[iac-github-ro]", "google_service_account_iam_member.impersonate[iac-github-rw]", "google_kms_crypto_key_iam_member.state[iac-github-rw]", "google_storage_bucket_iam_member.iac[iac-org-state iac-org-ro]", "google_storage_bucket_iam_member.iac[iac-org-state iac-org-rw]", "google_storage_bucket_iam_member.iac[iac-outputs iac-org-ro]", "google_storage_bucket_iam_member.iac[iac-outputs iac-org-rw]", "google_storage_bucket_iam_member.iac[iac-outputs iac-pf-ro]", "google_storage_bucket_iam_member.iac[iac-outputs iac-pf-rw]", "google_storage_managed_folder_iam_member.iac[iac-pf-ro]", "google_storage_managed_folder_iam_member.iac[iac-pf-rw]", "google_storage_managed_folder_iam_member.iac[iac-github-ro]", "google_storage_managed_folder_iam_member.iac[iac-github-rw]", "google_storage_bucket_iam_member.outputs[iac-pf-ro]", "google_storage_bucket_iam_member.outputs[iac-pf-rw]", "google_project_iam_member.iac_org_seed_updater", "google_project_iam_member.iac_org_logs_updater", "google_project_iam_member.iac_org_logs_role_viewer", "google_storage_bucket_iam_member.handed_on[iac-org-rw]"])
    error_message = "a grant other than acting as it, its stage's state key, its state places, (for a read-write account) its stages' configured roles (for the project factory's) its read of outputs/ in the state bucket, or (for iac-org-rw) its update of the seed and logs projects, its read of the logs project's roles and its write of outputs/0-bootstrap.json names one of FAST's IaC accounts"
  }
  assert {
    condition     = alltrue([for g in concat(values(google_storage_bucket_iam_member.state), [for k, g in google_storage_bucket_iam_member.outputs : g if !contains(["iac-pf-ro", "iac-pf-rw"], k)], [for k, g in google_storage_bucket_iam_member.handed_on : g if k != "iac-org-rw"]) : !strcontains(g.member, "serviceAccount:iac-")])
    error_message = "a grant on the state bucket itself, other than the project factory's read of outputs/ and iac-org-rw's write of outputs/0-bootstrap.json, names one of FAST's IaC accounts"
  }
}
