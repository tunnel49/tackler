# Scenario: Approved Apply runs sign with every App's key and read both Gandi tokens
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

run "approved_apply_runs_sign_and_read_gandi" {
  command = plan

  assert {
    condition     = try(google_kms_key_ring_iam_member.find_keys["apply"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_kms_key_ring_iam_member.find_keys["apply"].role == "roles/cloudkms.viewer" && google_kms_key_ring_iam_member.find_keys["apply"].key_ring_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa", false)
    error_message = "approved apply runs may not list the key ring (google_kms_key_ring_iam_member.find_keys[\"apply\"]: roles/cloudkms.viewer)"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.app_sign["readonly"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_kms_crypto_key_iam_member.app_sign["readonly"].role == "roles/cloudkms.signer" && google_kms_crypto_key_iam_member.app_sign["readonly"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-apprdo", false)
    error_message = "approved apply runs may not sign with the readonly App's key t49-apprdo (google_kms_crypto_key_iam_member.app_sign[\"readonly\"])"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.app_sign["repos"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_kms_crypto_key_iam_member.app_sign["repos"].role == "roles/cloudkms.signer" && google_kms_crypto_key_iam_member.app_sign["repos"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-apprep", false)
    error_message = "approved apply runs may not sign with the repos App's key t49-apprep (google_kms_crypto_key_iam_member.app_sign[\"repos\"])"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.app_sign["labels"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_kms_crypto_key_iam_member.app_sign["labels"].role == "roles/cloudkms.signer" && google_kms_crypto_key_iam_member.app_sign["labels"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-applab", false)
    error_message = "approved apply runs may not sign with the labels App's key t49-applab (google_kms_crypto_key_iam_member.app_sign[\"labels\"])"
  }
  assert {
    condition     = try(google_kms_crypto_key_iam_member.app_sign["planning"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_kms_crypto_key_iam_member.app_sign["planning"].role == "roles/cloudkms.signer" && google_kms_crypto_key_iam_member.app_sign["planning"].crypto_key_id == "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa/cryptoKeys/t49-applan", false)
    error_message = "approved apply runs may not sign with the planning App's key t49-applan (google_kms_crypto_key_iam_member.app_sign[\"planning\"])"
  }
  assert {
    condition     = try(google_secret_manager_secret_iam_member.gandi["gandi-read"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_secret_manager_secret_iam_member.gandi["gandi-read"].role == "roles/secretmanager.secretAccessor" && can(regex("^(projects/t49-seedaa/secrets/)?gandi-read$", google_secret_manager_secret_iam_member.gandi["gandi-read"].secret_id)), false)
    error_message = "approved apply runs may not read gandi-read (google_secret_manager_secret_iam_member.gandi[\"gandi-read\"])"
  }
  assert {
    condition     = try(google_secret_manager_secret_iam_member.gandi["gandi-write"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.approved/example/tackler:apply" && google_secret_manager_secret_iam_member.gandi["gandi-write"].role == "roles/secretmanager.secretAccessor" && can(regex("^(projects/t49-seedaa/secrets/)?gandi-write$", google_secret_manager_secret_iam_member.gandi["gandi-write"].secret_id)), false)
    error_message = "approved apply runs may not read gandi-write (google_secret_manager_secret_iam_member.gandi[\"gandi-write\"])"
  }
}
