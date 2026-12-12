# Scenario: A read-only identity reads its own state with its own key
# (specs/stage-access/spec.md in openspec/changes/stage-0-access/.)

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
      [for k, g in google_kms_key_ring_iam_member.find_keys : { address = "find_keys[${k}]", member = g.member, role = g.role, on = g.key_ring_id, cond = try(g.condition[0].expression, "") }],
    [{ address = "app_import_ring", member = google_kms_key_ring_iam_member.app_import.member, role = google_kms_key_ring_iam_member.app_import.role, on = google_kms_key_ring_iam_member.app_import.key_ring_id, cond = try(google_kms_key_ring_iam_member.app_import.condition[0].expression, "") }],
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
      [for k, g in google_kms_key_ring_iam_member.find_keys : { address = "find_keys[${k}]", member = g.member, role = g.role, on = g.key_ring_id, cond = try(g.condition[0].expression, "") }],
    [{ address = "app_import_ring", member = google_kms_key_ring_iam_member.app_import.member, role = google_kms_key_ring_iam_member.app_import.role, on = google_kms_key_ring_iam_member.app_import.key_ring_id, cond = try(google_kms_key_ring_iam_member.app_import.condition[0].expression, "") }],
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
      [for k, g in google_kms_key_ring_iam_member.find_keys : { address = "find_keys[${k}]", member = g.member, role = g.role, on = g.key_ring_id, cond = try(g.condition[0].expression, "") }],
    [{ address = "app_import_ring", member = google_kms_key_ring_iam_member.app_import.member, role = google_kms_key_ring_iam_member.app_import.role, on = google_kms_key_ring_iam_member.app_import.key_ring_id, cond = try(google_kms_key_ring_iam_member.app_import.condition[0].expression, "") }],
      [for k, g in google_secret_manager_secret_iam_member.gandi : { address = "gandi[${k}]", member = g.member, role = g.role, on = strcontains(g.secret_id, "/secrets/") ? g.secret_id : "projects/${g.project}/secrets/${g.secret_id}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_project_iam_member.stage : { address = "project[${k}]", member = g.member, role = g.role, on = "projects/${trimprefix(g.project, "projects/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_organization_iam_member.stage : { address = "organization[${k}]", member = g.member, role = g.role, on = "organizations/${trimprefix(g.org_id, "organizations/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_folder_iam_member.stage : { address = "folder[${k}]", member = g.member, role = g.role, on = "folders/${trimprefix(g.folder, "folders/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_billing_account_iam_member.stage : { address = "billing[${k}]", member = g.member, role = g.role, on = "billingAccounts/${trimprefix(g.billing_account_id, "billingAccounts/")}", cond = try(g.condition[0].expression, "") }],
    ) : x.on if x.member == "serviceAccount:tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com" && strcontains(x.on, "/cryptoKeys/")]) == toset(["projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st2aaa"])
    error_message = "tackler-workloads-ro has a grant on a key other than 2-workloads's state key t49-st2aaa"
  }
}
