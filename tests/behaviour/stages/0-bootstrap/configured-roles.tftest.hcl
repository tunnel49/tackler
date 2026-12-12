# Scenario: Configured roles reach the read-write identities
# (specs/stage-access/spec.md in openspec/changes/stage-0-access/.)
# Runs with configured-roles.org.yaml.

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

run "configured_roles_reach_read_write_identities" {
  command = plan

  assert {
    condition     = [for g in google_project_iam_member.stage : { on = trimprefix(g.project, "projects/"), role = g.role, member = g.member }] == [{ on = "t49-seedaa", role = "roles/cloudkms.admin", member = "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com" }]
    error_message = "the planned grants on the seed project t49-seedaa are not exactly roles/cloudkms.admin for tackler-bootstrap-rw"
  }
  assert {
    condition     = [for g in google_organization_iam_member.stage : { on = trimprefix(g.org_id, "organizations/"), role = g.role, member = g.member }] == [{ on = "100000000001", role = "roles/resourcemanager.organizationAdmin", member = "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com" }]
    error_message = "the planned grants on the organization 100000000001 are not exactly roles/resourcemanager.organizationAdmin for tackler-bootstrap-rw"
  }
  assert {
    condition     = [for g in google_billing_account_iam_member.stage : { on = trimprefix(g.billing_account_id, "billingAccounts/"), role = g.role, member = g.member }] == [{ on = "AAAAAA-BBBBBB-CCCCCC", role = "roles/billing.admin", member = "serviceAccount:tackler-bootstrap-rw@t49-seedaa.iam.gserviceaccount.com" }]
    error_message = "the planned grants on the billing account AAAAAA-BBBBBB-CCCCCC are not exactly roles/billing.admin for tackler-bootstrap-rw"
  }
  assert {
    condition     = [for g in google_folder_iam_member.stage : { on = trimprefix(g.folder, "folders/"), role = g.role, member = g.member }] == [{ on = "300000000003", role = "roles/resourcemanager.folderAdmin", member = "serviceAccount:tackler-resman-rw@t49-seedaa.iam.gserviceaccount.com" }]
    error_message = "the planned grants on the units folder 300000000003 are not exactly roles/resourcemanager.folderAdmin for tackler-resman-rw"
  }
}
