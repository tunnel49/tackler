# Scenario: Approved app-import runs import App keys and never touch a state key
# (openspec/specs/stage-access/spec.md, as changed by
# openspec/changes/signin-app-secret/specs/stage-access/spec.md: no secret other than
# github-app-signin.)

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

run "approved_app_import_runs_import_app_keys" {
  command = plan

  assert {
    condition     = try(google_kms_key_ring_iam_member.find_keys["app-import"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:app-import" && google_kms_key_ring_iam_member.find_keys["app-import"].role == "roles/cloudkms.viewer" && google_kms_key_ring_iam_member.find_keys["app-import"].key_ring_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa", false)
    error_message = "approved app-import runs may not list the key ring (google_kms_key_ring_iam_member.find_keys[\"app-import\"]: roles/cloudkms.viewer)"
  }
  assert {
    condition     = try(google_kms_key_ring_iam_member.app_import.member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:app-import" && google_kms_key_ring_iam_member.app_import.role == "projects/t49-seedaa/roles/tacklerImportJobs" && google_kms_key_ring_iam_member.app_import.key_ring_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa", false)
    error_message = "approved app-import runs may not use import jobs on the key ring (google_kms_key_ring_iam_member.app_import: projects/t49-seedaa/roles/tacklerImportJobs)"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.app_import["readonly"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:app-import" && google_kms_crypto_key_iam_member.app_import["readonly"].role == "projects/t49-seedaa/roles/tacklerKeyImporter" && google_kms_crypto_key_iam_member.app_import["readonly"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-apprdo", false)
    error_message = "approved app-import runs may not add versions to the readonly App's key t49-apprdo (google_kms_crypto_key_iam_member.app_import[\"readonly\"])"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.app_import["repos"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:app-import" && google_kms_crypto_key_iam_member.app_import["repos"].role == "projects/t49-seedaa/roles/tacklerKeyImporter" && google_kms_crypto_key_iam_member.app_import["repos"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-apprep", false)
    error_message = "approved app-import runs may not add versions to the repos App's key t49-apprep (google_kms_crypto_key_iam_member.app_import[\"repos\"])"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.app_import["labels"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:app-import" && google_kms_crypto_key_iam_member.app_import["labels"].role == "projects/t49-seedaa/roles/tacklerKeyImporter" && google_kms_crypto_key_iam_member.app_import["labels"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-applab", false)
    error_message = "approved app-import runs may not add versions to the labels App's key t49-applab (google_kms_crypto_key_iam_member.app_import[\"labels\"])"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.app_import["planning"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:app-import" && google_kms_crypto_key_iam_member.app_import["planning"].role == "projects/t49-seedaa/roles/tacklerKeyImporter" && google_kms_crypto_key_iam_member.app_import["planning"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-applan", false)
    error_message = "approved app-import runs may not add versions to the planning App's key t49-applan (google_kms_crypto_key_iam_member.app_import[\"planning\"])"
  }
  assert {
    condition     = alltrue([for x in concat(
      [for k, g in google_service_account_iam_member.impersonate : { address = "impersonate[${k}]", member = g.member, role = g.role, on = g.service_account_id, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_kms_crypto_key_iam_member.state : { address = "state_key[${k}]", member = g.member, role = g.role, on = g.crypto_key_id, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_kms_crypto_key_iam_member.app_sign : { address = "app_sign[${k}]", member = g.member, role = g.role, on = g.crypto_key_id, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_kms_crypto_key_iam_member.app_import : { address = "app_import_key[${k}]", member = g.member, role = g.role, on = g.crypto_key_id, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_storage_bucket_iam_member.state : { address = "bucket_state[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
      [for k, g in google_storage_bucket_iam_member.outputs : { address = "bucket_outputs[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
      [for k, g in google_storage_bucket_iam_member.handed_on : { address = "bucket_handed_on[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
      [for k, g in google_kms_key_ring_iam_member.find_keys : { address = "find_keys[${k}]", member = g.member, role = g.role, on = g.key_ring_id, cond = try(g.condition[0].expression, "") }],
    [{ address = "app_import_ring", member = google_kms_key_ring_iam_member.app_import.member, role = google_kms_key_ring_iam_member.app_import.role, on = google_kms_key_ring_iam_member.app_import.key_ring_id, cond = try(google_kms_key_ring_iam_member.app_import.condition[0].expression, "") }],
    [{ address = "list_keys", member = google_kms_key_ring_iam_member.list_keys.member, role = google_kms_key_ring_iam_member.list_keys.role, on = google_kms_key_ring_iam_member.list_keys.key_ring_id, cond = try(google_kms_key_ring_iam_member.list_keys.condition[0].expression, "") }],
      [for k, g in google_secret_manager_secret_iam_member.gandi : { address = "gandi[${k}]", member = g.member, role = g.role, on = strcontains(g.secret_id, "/secrets/") ? g.secret_id : "projects/${g.project}/secrets/${g.secret_id}", cond = try(g.condition[0].expression, "") }],
      [for g in [google_secret_manager_secret_iam_member.signin] : { address = "signin", member = g.member, role = g.role, on = strcontains(g.secret_id, "/secrets/") ? g.secret_id : "projects/${g.project}/secrets/${g.secret_id}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_project_iam_member.stage : { address = "project[${k}]", member = g.member, role = g.role, on = "projects/${trimprefix(g.project, "projects/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_organization_iam_member.stage : { address = "organization[${k}]", member = g.member, role = g.role, on = "organizations/${trimprefix(g.org_id, "organizations/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_folder_iam_member.stage : { address = "folder[${k}]", member = g.member, role = g.role, on = "folders/${trimprefix(g.folder, "folders/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_billing_account_iam_member.stage : { address = "billing[${k}]", member = g.member, role = g.role, on = "billingAccounts/${trimprefix(g.billing_account_id, "billingAccounts/")}", cond = try(g.condition[0].expression, "") }],
    ) : contains(["projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa", "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-apprdo", "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-apprep", "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-applab", "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-applan", "projects/t49-seedaa/secrets/github-app-signin"], x.on) if strcontains(x.member, "example/tackler:app-import")])
    error_message = "approved app-import runs hold a grant on something other than the key ring, the four App keys and github-app-signin (a state key, another secret or an identity)"
  }
}
