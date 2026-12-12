# Scenario: A missing input stops the plan
# (specs/stage-code/spec.md in openspec/changes/stage-0-access/.)
# The test inputs without seed_project_number. The plan must fail naming it: the Go test checks.

mock_provider "google" {}

# The test inputs (design.md, Decision 1).
variables {
  seed_project        = "t49-seedaa"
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

run "missing_input_stops_the_plan" {
  command = plan

}
