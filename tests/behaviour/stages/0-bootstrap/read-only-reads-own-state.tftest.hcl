# Scenario: A read-only identity reads its own state with its own key
# (openspec/specs/stage-access/spec.md.)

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

run "read_only_identities_read_their_own_state" {
  command = plan

  assert {
    condition     = try(google_kms_crypto_key_iam_member.state["bootstrap-ro"].member == "serviceAccount:tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com" && google_kms_crypto_key_iam_member.state["bootstrap-ro"].role == "roles/cloudkms.cryptoKeyEncrypterDecrypter" && google_kms_crypto_key_iam_member.state["bootstrap-ro"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st0aaa", false)
    error_message = "tackler-bootstrap-ro may not encrypt and decrypt with 0-bootstrap's state key t49-st0aaa (google_kms_crypto_key_iam_member.state[\"bootstrap-ro\"])"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.state["bootstrap-ro"].member == "serviceAccount:tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.state["bootstrap-ro"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.state["bootstrap-ro"].role == "roles/storage.objectViewer" && strcontains(google_storage_bucket_iam_member.state["bootstrap-ro"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/0-bootstrap/"), false)
    error_message = "tackler-bootstrap-ro may not read the objects under 0-bootstrap/ in the state bucket (google_storage_bucket_iam_member.state[\"bootstrap-ro\"]: roles/storage.objectViewer, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/0-bootstrap/)"
  }
  assert {
    condition     = toset([for x in concat(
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
      [for k, g in google_project_iam_member.stage : { address = "project[${k}]", member = g.member, role = g.role, on = "projects/${trimprefix(g.project, "projects/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_organization_iam_member.stage : { address = "organization[${k}]", member = g.member, role = g.role, on = "organizations/${trimprefix(g.org_id, "organizations/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_folder_iam_member.stage : { address = "folder[${k}]", member = g.member, role = g.role, on = "folders/${trimprefix(g.folder, "folders/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_billing_account_iam_member.stage : { address = "billing[${k}]", member = g.member, role = g.role, on = "billingAccounts/${trimprefix(g.billing_account_id, "billingAccounts/")}", cond = try(g.condition[0].expression, "") }],
    ) : x.on if x.member == "serviceAccount:tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com" && strcontains(x.on, "/cryptoKeys/")]) == toset(["projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st0aaa"])
    error_message = "tackler-bootstrap-ro has a grant on a key other than 0-bootstrap's state key t49-st0aaa"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.state["resman-ro"].member == "serviceAccount:tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com" && google_kms_crypto_key_iam_member.state["resman-ro"].role == "roles/cloudkms.cryptoKeyEncrypterDecrypter" && google_kms_crypto_key_iam_member.state["resman-ro"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st1aaa", false)
    error_message = "tackler-resman-ro may not encrypt and decrypt with 1-resman's state key t49-st1aaa (google_kms_crypto_key_iam_member.state[\"resman-ro\"])"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.state["resman-ro"].member == "serviceAccount:tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.state["resman-ro"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.state["resman-ro"].role == "roles/storage.objectViewer" && strcontains(google_storage_bucket_iam_member.state["resman-ro"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/1-resman/"), false)
    error_message = "tackler-resman-ro may not read the objects under 1-resman/ in the state bucket (google_storage_bucket_iam_member.state[\"resman-ro\"]: roles/storage.objectViewer, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/1-resman/)"
  }
  assert {
    condition     = toset([for x in concat(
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
      [for k, g in google_project_iam_member.stage : { address = "project[${k}]", member = g.member, role = g.role, on = "projects/${trimprefix(g.project, "projects/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_organization_iam_member.stage : { address = "organization[${k}]", member = g.member, role = g.role, on = "organizations/${trimprefix(g.org_id, "organizations/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_folder_iam_member.stage : { address = "folder[${k}]", member = g.member, role = g.role, on = "folders/${trimprefix(g.folder, "folders/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_billing_account_iam_member.stage : { address = "billing[${k}]", member = g.member, role = g.role, on = "billingAccounts/${trimprefix(g.billing_account_id, "billingAccounts/")}", cond = try(g.condition[0].expression, "") }],
    ) : x.on if x.member == "serviceAccount:tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com" && strcontains(x.on, "/cryptoKeys/")]) == toset(["projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st1aaa"])
    error_message = "tackler-resman-ro has a grant on a key other than 1-resman's state key t49-st1aaa"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.state["workloads-ro"].member == "serviceAccount:tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com" && google_kms_crypto_key_iam_member.state["workloads-ro"].role == "roles/cloudkms.cryptoKeyEncrypterDecrypter" && google_kms_crypto_key_iam_member.state["workloads-ro"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st2aaa", false)
    error_message = "tackler-workloads-ro may not encrypt and decrypt with 2-workloads's state key t49-st2aaa (google_kms_crypto_key_iam_member.state[\"workloads-ro\"])"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.state["workloads-ro"].member == "serviceAccount:tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.state["workloads-ro"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.state["workloads-ro"].role == "roles/storage.objectViewer" && strcontains(google_storage_bucket_iam_member.state["workloads-ro"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/2-workloads/"), false)
    error_message = "tackler-workloads-ro may not read the objects under 2-workloads/ in the state bucket (google_storage_bucket_iam_member.state[\"workloads-ro\"]: roles/storage.objectViewer, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/2-workloads/)"
  }
  assert {
    condition     = toset([for x in concat(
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
      [for k, g in google_project_iam_member.stage : { address = "project[${k}]", member = g.member, role = g.role, on = "projects/${trimprefix(g.project, "projects/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_organization_iam_member.stage : { address = "organization[${k}]", member = g.member, role = g.role, on = "organizations/${trimprefix(g.org_id, "organizations/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_folder_iam_member.stage : { address = "folder[${k}]", member = g.member, role = g.role, on = "folders/${trimprefix(g.folder, "folders/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_billing_account_iam_member.stage : { address = "billing[${k}]", member = g.member, role = g.role, on = "billingAccounts/${trimprefix(g.billing_account_id, "billingAccounts/")}", cond = try(g.condition[0].expression, "") }],
    ) : x.on if x.member == "serviceAccount:tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com" && strcontains(x.on, "/cryptoKeys/")]) == toset(["projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st2aaa"])
    error_message = "tackler-workloads-ro has a grant on a key other than 2-workloads's state key t49-st2aaa"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.state["project-factory-ro"].member == "serviceAccount:tackler-project-factory-ro@t49-seedaa.iam.gserviceaccount.com" && google_kms_crypto_key_iam_member.state["project-factory-ro"].role == "roles/cloudkms.cryptoKeyEncrypterDecrypter" && google_kms_crypto_key_iam_member.state["project-factory-ro"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-stpfaa", false)
    error_message = "tackler-project-factory-ro may not encrypt and decrypt with 2-project-factory's state key t49-stpfaa (google_kms_crypto_key_iam_member.state[\"project-factory-ro\"])"
  }
  assert {
    condition     = try(google_storage_bucket_iam_member.state["project-factory-ro"].member == "serviceAccount:tackler-project-factory-ro@t49-seedaa.iam.gserviceaccount.com" && trimprefix(google_storage_bucket_iam_member.state["project-factory-ro"].bucket, "b/") == "t49-tackler-state-aaaaaa" && google_storage_bucket_iam_member.state["project-factory-ro"].role == "roles/storage.objectViewer" && strcontains(google_storage_bucket_iam_member.state["project-factory-ro"].condition[0].expression, "projects/_/buckets/t49-tackler-state-aaaaaa/objects/2-project-factory/"), false)
    error_message = "tackler-project-factory-ro may not read the objects under 2-project-factory/ in the state bucket (google_storage_bucket_iam_member.state[\"project-factory-ro\"]: roles/storage.objectViewer, condition on projects/_/buckets/t49-tackler-state-aaaaaa/objects/2-project-factory/)"
  }
  assert {
    condition     = toset([for x in concat(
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
      [for k, g in google_project_iam_member.stage : { address = "project[${k}]", member = g.member, role = g.role, on = "projects/${trimprefix(g.project, "projects/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_organization_iam_member.stage : { address = "organization[${k}]", member = g.member, role = g.role, on = "organizations/${trimprefix(g.org_id, "organizations/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_folder_iam_member.stage : { address = "folder[${k}]", member = g.member, role = g.role, on = "folders/${trimprefix(g.folder, "folders/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_billing_account_iam_member.stage : { address = "billing[${k}]", member = g.member, role = g.role, on = "billingAccounts/${trimprefix(g.billing_account_id, "billingAccounts/")}", cond = try(g.condition[0].expression, "") }],
    ) : x.on if x.member == "serviceAccount:tackler-project-factory-ro@t49-seedaa.iam.gserviceaccount.com" && strcontains(x.on, "/cryptoKeys/")]) == toset(["projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-stpfaa"])
    error_message = "tackler-project-factory-ro has a grant on a key other than 2-project-factory's state key t49-stpfaa"
  }
}
