# Scenario: Approved Apply runs act as every read-write identity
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

run "approved_apply_runs_act_as_read_write_identities" {
  command = plan

  assert {
    condition     = try(google_service_account_iam_member.impersonate["bootstrap-rw"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_service_account_iam_member.impersonate["bootstrap-rw"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["bootstrap-rw"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "approved apply runs may not act as tackler-bootstrap-rw (google_service_account_iam_member.impersonate[\"bootstrap-rw\"])"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["resman-rw"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_service_account_iam_member.impersonate["resman-rw"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["resman-rw"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "approved apply runs may not act as tackler-resman-rw (google_service_account_iam_member.impersonate[\"resman-rw\"])"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["workloads-rw"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_service_account_iam_member.impersonate["workloads-rw"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["workloads-rw"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "approved apply runs may not act as tackler-workloads-rw (google_service_account_iam_member.impersonate[\"workloads-rw\"])"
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
    ) : x.on if x.member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && strcontains(x.on, "/serviceAccounts/")]) == toset(["projects/t49-seedaa/serviceAccounts/tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com", "projects/t49-seedaa/serviceAccounts/tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com", "projects/t49-seedaa/serviceAccounts/tackler-workloads-rw@t49-seedaa.iam.gserviceaccount.com"])
    error_message = "approved apply runs may act as an identity other than the three read-write ones"
  }
}
