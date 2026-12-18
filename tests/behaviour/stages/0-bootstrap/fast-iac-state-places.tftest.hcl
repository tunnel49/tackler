# Scenario: The role and the managed folder are planned
# Scenario: A read-only IaC account can't write its state place
# Scenario: Stage 0's accounts reach iac-org-state
# Scenario: The project factory's accounts reach their managed folder
# Scenario: Both stages' accounts reach iac-outputs
# (openspec/specs/stage-code/spec.md and stage-access/spec.md, change fast-iac-state-places.)
# Every bucket and managed folder grant of stage 0 is read (design.md Decision 6's addresses).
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
# FAST's buckets' names (t49-<result>) and FAST's read-only role, given in this file only (it checks grants on them).
override_resource {
  target = random_string.bucket["iac-org-state"]
  values = { result = "orgsta" }
}
override_resource {
  target = random_string.bucket["iac-stage-state"]
  values = { result = "stgsta" }
}
override_resource {
  target = random_string.bucket["iac-outputs"]
  values = { result = "outpts" }
}
override_resource {
  target = google_project_iam_custom_role.storage_viewer
  values = { name = "projects/t49-seedaa/roles/storageViewer" }
}

run "the_role_and_the_managed_folder_are_planned" {
  command = plan

  assert {
    condition     = google_project_iam_custom_role.storage_viewer.project == "t49-seedaa" && google_project_iam_custom_role.storage_viewer.role_id == "storageViewer"
    error_message = "no custom role storageViewer is planned in t49-seedaa"
  }
  assert {
    condition     = [for f in google_storage_managed_folder.stage : "${f.bucket} ${f.name}"] == ["t49-stgsta 2-project-factory/"]
    error_message = "the planned managed folders are not exactly 2-project-factory/ in iac-stage-state (t49-stgsta)"
  }
}

run "a_read_only_iac_account_cant_write_its_state_place" {
  command = plan

  assert {
    condition = toset(google_project_iam_custom_role.storage_viewer.permissions) == toset([
      "storage.buckets.get", "storage.buckets.getIamPolicy", "storage.buckets.getObjectInsights",
      "storage.buckets.list", "storage.buckets.listEffectiveTags", "storage.buckets.listTagBindings",
      "storage.managedFolders.get", "storage.managedFolders.getIamPolicy", "storage.managedFolders.list",
      "storage.multipartUploads.list", "storage.multipartUploads.listParts", "storage.objects.get",
      "storage.objects.getIamPolicy", "storage.objects.list",
    ])
    error_message = "storageViewer's permissions are not exactly FAST v61.0.0's"
  }
  assert {
    condition     = length([for p in google_project_iam_custom_role.storage_viewer.permissions : p if can(regex("\\.(create|delete|update|setIamPolicy|restore|move|overrideUnlockedRetention|abort)$", p))]) == 0
    error_message = "storageViewer holds a permission that writes"
  }
}

run "stage_0s_accounts_reach_iac_org_state" {
  command = plan

  assert {
    condition = toset([for g in google_storage_bucket_iam_member.iac : "${g.member} ${g.role}" if g.bucket == "t49-orgsta"]) == toset([
      "serviceAccount:iac-org-rw@t49-seedaa.iam.gserviceaccount.com roles/storage.admin",
      "serviceAccount:iac-org-ro@t49-seedaa.iam.gserviceaccount.com projects/t49-seedaa/roles/storageViewer",
    ])
    error_message = "the grants on iac-org-state are not exactly iac-org-rw's storage.admin and iac-org-ro's storageViewer"
  }
  assert {
    condition = alltrue([for g in concat(values(google_storage_bucket_iam_member.state), values(google_storage_bucket_iam_member.outputs), values(google_storage_bucket_iam_member.handed_on)) : g.bucket != "t49-orgsta"])
    error_message = "another grant is on iac-org-state"
  }
  assert {
    condition     = alltrue([for g in google_storage_bucket_iam_member.iac : try(length(g.condition), 0) == 0])
    error_message = "a grant on FAST's buckets has a condition, want the whole bucket as FAST grants it"
  }
}

run "the_project_factorys_accounts_reach_their_managed_folder" {
  command = plan

  assert {
    condition = toset([for g in google_storage_managed_folder_iam_member.iac : "${g.bucket} ${g.managed_folder} ${g.member} ${g.role}"]) == toset([
      "t49-stgsta 2-project-factory/ serviceAccount:iac-pf-rw@t49-seedaa.iam.gserviceaccount.com roles/storage.admin",
      "t49-stgsta 2-project-factory/ serviceAccount:iac-pf-ro@t49-seedaa.iam.gserviceaccount.com projects/t49-seedaa/roles/storageViewer",
    ])
    error_message = "the managed folder grants are not exactly iac-pf-rw's storage.admin and iac-pf-ro's storageViewer on 2-project-factory/"
  }
  assert {
    condition = alltrue([for g in concat(values(google_storage_bucket_iam_member.iac), values(google_storage_bucket_iam_member.state), values(google_storage_bucket_iam_member.outputs), values(google_storage_bucket_iam_member.handed_on)) : g.bucket != "t49-stgsta"])
    error_message = "a grant is on the bucket iac-stage-state itself"
  }
}

run "both_stages_accounts_reach_iac_outputs" {
  command = plan

  assert {
    condition = toset([for g in google_storage_bucket_iam_member.iac : "${g.member} ${g.role}" if g.bucket == "t49-outpts"]) == toset([
      "serviceAccount:iac-org-rw@t49-seedaa.iam.gserviceaccount.com roles/storage.admin",
      "serviceAccount:iac-pf-rw@t49-seedaa.iam.gserviceaccount.com roles/storage.admin",
      "serviceAccount:iac-org-ro@t49-seedaa.iam.gserviceaccount.com projects/t49-seedaa/roles/storageViewer",
      "serviceAccount:iac-pf-ro@t49-seedaa.iam.gserviceaccount.com projects/t49-seedaa/roles/storageViewer",
    ])
    error_message = "the grants on iac-outputs are not exactly storage.admin for iac-org-rw and iac-pf-rw and storageViewer for iac-org-ro and iac-pf-ro"
  }
  assert {
    condition     = alltrue([for g in concat(values(google_storage_bucket_iam_member.state), values(google_storage_bucket_iam_member.outputs), values(google_storage_bucket_iam_member.handed_on)) : g.bucket != "t49-outpts"])
    error_message = "another grant is on iac-outputs"
  }
}
