# Scenario: Only this repository's main branch is trusted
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

run "only_main_of_the_test_repository_is_trusted" {
  command = plan

  assert {
    condition     = try(google_iam_workload_identity_pool.github.workload_identity_pool_id == "github" && google_iam_workload_identity_pool_provider.tackler.workload_identity_pool_id == "github" && google_iam_workload_identity_pool_provider.tackler.workload_identity_pool_provider_id == "tackler", false)
    error_message = "the identity provider is not tackler in the pool github"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_condition, ""), "/\\s+/", ""), "\"", "'"), "assertion.repository")
    error_message = "the identity provider's attribute_condition does not check the repository: assertion.repository is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_condition, ""), "/\\s+/", ""), "\"", "'"), "'example/tackler'")
    error_message = "the identity provider's attribute_condition does not check the test repository (example/tackler): 'example/tackler' is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_condition, ""), "/\\s+/", ""), "\"", "'"), "assertion.repository_id")
    error_message = "the identity provider's attribute_condition does not check the repository ID: assertion.repository_id is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_condition, ""), "/\\s+/", ""), "\"", "'"), "'1001'")
    error_message = "the identity provider's attribute_condition does not check the test repository ID (1001): '1001' is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_condition, ""), "/\\s+/", ""), "\"", "'"), "assertion.repository_owner_id")
    error_message = "the identity provider's attribute_condition does not check the owner ID: assertion.repository_owner_id is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_condition, ""), "/\\s+/", ""), "\"", "'"), "'2002'")
    error_message = "the identity provider's attribute_condition does not check the test owner ID (2002): '2002' is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_condition, ""), "/\\s+/", ""), "\"", "'"), "assertion.ref")
    error_message = "the identity provider's attribute_condition does not check the branch: assertion.ref is missing"
  }
  assert {
    condition     = strcontains(replace(replace(try(google_iam_workload_identity_pool_provider.tackler.attribute_condition, ""), "/\\s+/", ""), "\"", "'"), "'refs/heads/main'")
    error_message = "the identity provider's attribute_condition does not check refs/heads/main: 'refs/heads/main' is missing"
  }
}
