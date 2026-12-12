# The custom roles app-import's grants name
# (openspec/changes/archive/2026-12-12-stage-0-access/design.md, Decision 2): in the seed project,
# with main's permissions, so importing an App key can't sign, decrypt, destroy or touch a state
# key. Run by tests/behaviour/stages/own_tests_test.go.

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
  units_folder    = "300000000003"
}

run "custom_roles_have_mains_permissions" {
  command = plan

  assert {
    condition     = google_project_iam_custom_role.key_importer.project == "t49-seedaa" && google_project_iam_custom_role.key_importer.role_id == "tacklerKeyImporter"
    error_message = "tacklerKeyImporter is not in the seed project"
  }
  assert {
    condition     = toset(google_project_iam_custom_role.key_importer.permissions) == toset(["cloudkms.cryptoKeys.get", "cloudkms.cryptoKeyVersions.create", "cloudkms.cryptoKeyVersions.get", "cloudkms.cryptoKeyVersions.list"])
    error_message = "tacklerKeyImporter's permissions are not main's"
  }
  assert {
    condition     = google_project_iam_custom_role.import_jobs.project == "t49-seedaa" && google_project_iam_custom_role.import_jobs.role_id == "tacklerImportJobs"
    error_message = "tacklerImportJobs is not in the seed project"
  }
  assert {
    condition     = toset(google_project_iam_custom_role.import_jobs.permissions) == toset(["cloudkms.importJobs.create", "cloudkms.importJobs.get", "cloudkms.importJobs.useToImport"])
    error_message = "tacklerImportJobs' permissions are not main's"
  }
}
