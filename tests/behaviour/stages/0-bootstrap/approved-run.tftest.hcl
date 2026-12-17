# Scenario: A run counts as approved only when the approver started its first attempt
# (openspec/specs/stage-access/spec.md.)
# Runs with approved-run.org-setup/ (approver ID 424242). The mapping is a CEL expression, which
# OpenTofu can't evaluate: the test checks that it reads every claim the scenario names.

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

run "approved_runs_are_marked" {
  command = plan

  assert {
    condition     = replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'") != ""
    error_message = "the identity provider (google_iam_workload_identity_pool_provider.tackler) maps no attribute.approved"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), "assertion.event_name")
    error_message = "attribute.approved does not check the event (a run started by hand): assertion.event_name is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), "'workflow_dispatch'")
    error_message = "attribute.approved does not check a manual run (workflow_dispatch): 'workflow_dispatch' is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), "assertion.actor_id")
    error_message = "attribute.approved does not check who started the run: assertion.actor_id is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), "'424242'")
    error_message = "attribute.approved does not check the approver ID from config/gcp/org-setup/cicd.yaml (424242 in this test): '424242' is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), "assertion.run_attempt")
    error_message = "attribute.approved does not check the run's attempt: assertion.run_attempt is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), "'1'")
    error_message = "attribute.approved does not check the first attempt ('1'): '1' is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), "assertion.workflow_ref")
    error_message = "attribute.approved does not check the run's workflow: assertion.workflow_ref is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), "assertion.job_workflow_ref")
    error_message = "attribute.approved does not check the job's workflow (no reusable workflow it calls): assertion.job_workflow_ref is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), ".github/workflows/")
    error_message = "attribute.approved does not check the workflow named after the environment: .github/workflows/ is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), "assertion.environment")
    error_message = "attribute.approved does not check the run's environment: assertion.environment is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), "@refs/heads/main")
    error_message = "attribute.approved does not check main (@refs/heads/main): @refs/heads/main is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), "'none'")
    error_message = "attribute.approved does not check 'none' for every other run: 'none' is missing"
  }
  assert {
    condition     = !strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_mapping["attribute.approved"], ""), "/\\s+/", ""), "\"", "'"), "97741965")
    error_message = "attribute.approved names main's approver ID instead of the one in config/gcp/org-setup/cicd.yaml"
  }
}
