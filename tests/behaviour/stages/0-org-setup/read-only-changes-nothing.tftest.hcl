# Scenario: A read-only identity can create, replace or delete nothing
# (openspec/specs/stage-access/spec.md.)

mock_provider "google" {}

# The test inputs (design.md, Decision 1).
variables {
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  state_bucket        = "t49-tackler-state-aaaaaa"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  state_keys = {
    "0-org-setup" = "t49-st0aaa"
    "1-resman"    = "t49-st1aaa"
    "2-github"    = "t49-st2aaa"
    "3-weave"     = "t49-st3aaa"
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
  target = google_service_account.iac["iac-weave-ro"]
  values = {
    email = "iac-weave-ro@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-weave-ro@t49-seedaa.iam.gserviceaccount.com"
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
  target = google_service_account.iac["iac-weave-rw"]
  values = {
    email = "iac-weave-rw@t49-seedaa.iam.gserviceaccount.com"
    name  = "projects/t49-seedaa/serviceAccounts/iac-weave-rw@t49-seedaa.iam.gserviceaccount.com"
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
  target = google_kms_crypto_key.state["weave"]
  values = { id = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-st3aaa" }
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

run "read_only_identities_change_nothing" {
  command = plan

  assert {
    condition = alltrue([for x in concat(
      [for k, g in google_service_account_iam_member.impersonate : { address = "impersonate[${k}]", member = g.member, role = g.role, on = g.service_account_id, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_kms_crypto_key_iam_member.state : { address = "state_key[${k}]", member = g.member, role = g.role, on = g.crypto_key_id, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_kms_crypto_key_iam_member.app_sign : { address = "app_sign[${k}]", member = g.member, role = g.role, on = g.crypto_key_id, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_kms_crypto_key_iam_member.app_import : { address = "app_import_key[${k}]", member = g.member, role = g.role, on = g.crypto_key_id, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_storage_bucket_iam_member.iac : { address = "bucket_iac[${k}]", member = g.member, role = g.role, on = trimprefix(g.bucket, "b/"), cond = try(g.condition[0].expression, "") }],
      [for k, g in google_storage_managed_folder_iam_member.iac : { address = "folder_iac[${k}]", member = g.member, role = g.role, on = g.managed_folder, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_kms_key_ring_iam_member.find_keys : { address = "find_keys[${k}]", member = g.member, role = g.role, on = g.key_ring_id, cond = try(g.condition[0].expression, "") }],
      [{ address = "app_import_ring", member = google_kms_key_ring_iam_member.app_import.member, role = google_kms_key_ring_iam_member.app_import.role, on = google_kms_key_ring_iam_member.app_import.key_ring_id, cond = try(google_kms_key_ring_iam_member.app_import.condition[0].expression, "") }],
      [{ address = "list_keys", member = google_kms_key_ring_iam_member.list_keys.member, role = google_kms_key_ring_iam_member.list_keys.role, on = google_kms_key_ring_iam_member.list_keys.key_ring_id, cond = try(google_kms_key_ring_iam_member.list_keys.condition[0].expression, "") }],
      [for k, g in google_secret_manager_secret_iam_member.gandi : { address = "gandi[${k}]", member = g.member, role = g.role, on = strcontains(g.secret_id, "/secrets/") ? g.secret_id : "projects/${g.project}/secrets/${g.secret_id}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_project_iam_member.stage : { address = "project[${k}]", member = g.member, role = g.role, on = "projects/${trimprefix(g.project, "projects/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_organization_iam_member.stage : { address = "organization[${k}]", member = g.member, role = g.role, on = "organizations/${trimprefix(g.org_id, "organizations/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_folder_iam_member.stage : { address = "folder[${k}]", member = g.member, role = g.role, on = "folders/${trimprefix(g.folder, "folders/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_billing_account_iam_member.stage : { address = "billing[${k}]", member = g.member, role = g.role, on = "billingAccounts/${trimprefix(g.billing_account_id, "billingAccounts/")}", cond = try(g.condition[0].expression, "") }],
    ) : contains(["roles/storage.objectViewer", "roles/cloudkms.cryptoKeyEncrypterDecrypter"], x.role) if can(regex("^serviceAccount:iac-[a-z]+-ro@", x.member))])
    error_message = "a read-only identity holds a role other than roles/storage.objectViewer and roles/cloudkms.cryptoKeyEncrypterDecrypter: it could create, overwrite or delete an object, act as another identity, sign or read a secret"
  }
  assert {
    condition = length([for x in concat(
      [for k, g in google_service_account_iam_member.impersonate : { address = "impersonate[${k}]", member = g.member, role = g.role, on = g.service_account_id, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_kms_crypto_key_iam_member.state : { address = "state_key[${k}]", member = g.member, role = g.role, on = g.crypto_key_id, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_kms_crypto_key_iam_member.app_sign : { address = "app_sign[${k}]", member = g.member, role = g.role, on = g.crypto_key_id, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_kms_crypto_key_iam_member.app_import : { address = "app_import_key[${k}]", member = g.member, role = g.role, on = g.crypto_key_id, cond = try(g.condition[0].expression, "") }],
      [for k, g in google_kms_key_ring_iam_member.find_keys : { address = "find_keys[${k}]", member = g.member, role = g.role, on = g.key_ring_id, cond = try(g.condition[0].expression, "") }],
      [{ address = "app_import_ring", member = google_kms_key_ring_iam_member.app_import.member, role = google_kms_key_ring_iam_member.app_import.role, on = google_kms_key_ring_iam_member.app_import.key_ring_id, cond = try(google_kms_key_ring_iam_member.app_import.condition[0].expression, "") }],
      [{ address = "list_keys", member = google_kms_key_ring_iam_member.list_keys.member, role = google_kms_key_ring_iam_member.list_keys.role, on = google_kms_key_ring_iam_member.list_keys.key_ring_id, cond = try(google_kms_key_ring_iam_member.list_keys.condition[0].expression, "") }],
      [for k, g in google_secret_manager_secret_iam_member.gandi : { address = "gandi[${k}]", member = g.member, role = g.role, on = strcontains(g.secret_id, "/secrets/") ? g.secret_id : "projects/${g.project}/secrets/${g.secret_id}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_project_iam_member.stage : { address = "project[${k}]", member = g.member, role = g.role, on = "projects/${trimprefix(g.project, "projects/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_organization_iam_member.stage : { address = "organization[${k}]", member = g.member, role = g.role, on = "organizations/${trimprefix(g.org_id, "organizations/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_folder_iam_member.stage : { address = "folder[${k}]", member = g.member, role = g.role, on = "folders/${trimprefix(g.folder, "folders/")}", cond = try(g.condition[0].expression, "") }],
      [for k, g in google_billing_account_iam_member.stage : { address = "billing[${k}]", member = g.member, role = g.role, on = "billingAccounts/${trimprefix(g.billing_account_id, "billingAccounts/")}", cond = try(g.condition[0].expression, "") }],
    ) : x if can(regex("^serviceAccount:iac-[a-z]+-ro@", x.member)) && (strcontains(x.on, "/serviceAccounts/") || strcontains(x.on, "/secrets/") || x.role == "roles/cloudkms.signer" || x.role == "roles/iam.serviceAccountTokenCreator")]) == 0
    error_message = "a read-only identity may act as another identity, sign with a key or read a secret"
  }
}
