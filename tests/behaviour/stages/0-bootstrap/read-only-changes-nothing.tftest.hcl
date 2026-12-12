# Scenario: A read-only identity can create, replace or delete nothing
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

run "read_only_identities_change_nothing" {
  command = plan

  assert {
    condition     = alltrue([for x in concat(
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
    ) : contains(["roles/storage.objectViewer", "roles/cloudkms.cryptoKeyEncrypterDecrypter"], x.role) if can(regex("^serviceAccount:tackler-[a-z]+-ro@", x.member))])
    error_message = "a read-only identity holds a role other than roles/storage.objectViewer and roles/cloudkms.cryptoKeyEncrypterDecrypter: it could create, overwrite or delete an object, act as another identity, sign or read a secret"
  }
  assert {
    condition     = length([for x in concat(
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
    ) : x if can(regex("^serviceAccount:tackler-[a-z]+-ro@", x.member)) && (strcontains(x.on, "/serviceAccounts/") || strcontains(x.on, "/secrets/") || x.role == "roles/cloudkms.signer" || x.role == "roles/iam.serviceAccountTokenCreator")]) == 0
    error_message = "a read-only identity may act as another identity, sign with a key or read a secret"
  }
}
