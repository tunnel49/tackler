# Scenario: Destroying a key or the bucket fails
# (specs/stage-code/spec.md in openspec/changes/stage-0-access/.)
# Run 1 applies with the stand-in provider. mock_provider never asks for a replacement, so run 2
# plans with the real google provider (no refresh, a placeholder token that is no credential, and
# the Go test points every proxy at a closed port, so no request can leave): the name change
# needs a replacement, which prevent_destroy must refuse. The Go test checks that this run fails
# on that object's prevent_destroy (not only on another object's).

mock_provider "google" {}

provider "google" {
  alias        = "planner"
  access_token = "not-a-credential"
  project      = "t49-seedaa"
}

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

run "apply_with_the_test_inputs" {
  command = apply
}

run "plan_with_a_state_key_renamed" {
  command   = plan
  providers = {
    google = google.planner
  }
  plan_options {
    refresh = false
  }
  variables {
    state_keys = {
      "0-bootstrap" = "t49-st0aaa"
      "1-resman"    = "t49-st1bbb"
      "2-workloads" = "t49-st2aaa"
    }
  }
}
