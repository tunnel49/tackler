# Scenario: The plan environment acts as each read-only identity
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

run "plan_environment_acts_as_read_only_identities" {
  command = plan

  assert {
    condition     = try(google_service_account_iam_member.impersonate["bootstrap-ro"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan" && google_service_account_iam_member.impersonate["bootstrap-ro"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["bootstrap-ro"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-bootstrap-ro@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the plan environment may not act as tackler-bootstrap-ro (google_service_account_iam_member.impersonate[\"bootstrap-ro\"])"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["resman-ro"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan" && google_service_account_iam_member.impersonate["resman-ro"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["resman-ro"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-resman-ro@t49-seedaa.iam.gserviceaccount.com", "projects/t49-seedaa/serviceAccounts/tackler-project-factory-ro@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the plan environment may not act as tackler-resman-ro (google_service_account_iam_member.impersonate[\"resman-ro\"])"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["project-factory-ro"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan" && google_service_account_iam_member.impersonate["project-factory-ro"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["project-factory-ro"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-project-factory-ro@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the plan environment may not act as tackler-project-factory-ro (google_service_account_iam_member.impersonate[\"project-factory-ro\"])"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["workloads-ro"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan" && google_service_account_iam_member.impersonate["workloads-ro"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["workloads-ro"].service_account_id == "projects/t49-seedaa/serviceAccounts/tackler-workloads-ro@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the plan environment may not act as tackler-workloads-ro (google_service_account_iam_member.impersonate[\"workloads-ro\"])"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["iac-org-ro"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan" && google_service_account_iam_member.impersonate["iac-org-ro"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["iac-org-ro"].service_account_id == "projects/t49-seedaa/serviceAccounts/iac-org-ro@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the plan environment may not act as iac-org-ro (google_service_account_iam_member.impersonate[\"iac-org-ro\"])"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["iac-pf-ro"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan" && google_service_account_iam_member.impersonate["iac-pf-ro"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["iac-pf-ro"].service_account_id == "projects/t49-seedaa/serviceAccounts/iac-pf-ro@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the plan environment may not act as iac-pf-ro (google_service_account_iam_member.impersonate[\"iac-pf-ro\"])"
  }
  assert {
    condition     = try(google_service_account_iam_member.impersonate["iac-github-ro"].member == "principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/example/tackler:plan" && google_service_account_iam_member.impersonate["iac-github-ro"].role == "roles/iam.serviceAccountTokenCreator" && google_service_account_iam_member.impersonate["iac-github-ro"].service_account_id == "projects/t49-seedaa/serviceAccounts/iac-github-ro@t49-seedaa.iam.gserviceaccount.com", false)
    error_message = "the plan environment may not act as iac-github-ro (google_service_account_iam_member.impersonate[\"iac-github-ro\"])"
  }
}
