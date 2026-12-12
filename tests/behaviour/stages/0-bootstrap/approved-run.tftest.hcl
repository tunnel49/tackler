# Scenario: A run counts as approved only when the approver started its first attempt
# (specs/stage-access/spec.md in openspec/changes/stage-0-access/.)
# Runs with approved-run.org.yaml (approver ID 424242). The mapping is a CEL expression, which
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
  units_folder        = "300000000003"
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
    error_message = "attribute.approved does not check the approver ID from config/gcp/org.yaml (424242 in this test): '424242' is missing"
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
    error_message = "attribute.approved names main's approver ID instead of the one in config/gcp/org.yaml"
  }
}
