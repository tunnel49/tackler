# Stage 0's inputs are checked before anything is planned
# (openspec/changes/archive/2026-12-12-stage-0-access/design.md, Decision 3): each run gives one
# input a value of the wrong form. Mechanics, not a spec scenario; run by
# tests/behaviour/stages/own_tests_test.go.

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

run "valid_inputs_are_accepted" {
  command = plan
}

run "seed_project_not_opaque" {
  command = plan
  variables {
    seed_project = "tackler-seed"
  }
  expect_failures = [var.seed_project]
}

run "seed_project_number_not_digits" {
  command = plan
  variables {
    seed_project_number = "12345678901a"
  }
  expect_failures = [var.seed_project_number]
}

run "state_bucket_not_opaque" {
  command = plan
  variables {
    state_bucket = "tackler-state"
  }
  expect_failures = [var.state_bucket]
}

run "key_ring_in_another_project" {
  command = plan
  variables {
    kms_key_ring = "projects/t49-otherr/locations/europe-north1/keyRings/t49-ringaa"
  }
  expect_failures = [var.kms_key_ring]
}

run "key_ring_in_another_location" {
  command = plan
  variables {
    kms_key_ring = "projects/t49-seedaa/locations/europe-west1/keyRings/t49-ringaa"
  }
  expect_failures = [var.kms_key_ring]
}

run "key_ring_name_not_opaque" {
  command = plan
  variables {
    kms_key_ring = "projects/t49-seedaa/locations/europe-north1/keyRings/tackler"
  }
  expect_failures = [var.kms_key_ring]
}

run "state_keys_missing_a_stage" {
  command = plan
  variables {
    state_keys = { "0-bootstrap" = "t49-st0aaa", "1-resman" = "t49-st1aaa" }
  }
  expect_failures = [var.state_keys]
}

run "state_keys_unknown_stage" {
  command = plan
  variables {
    state_keys = { "0-bootstrap" = "t49-st0aaa", "1-resman" = "t49-st1aaa", "2-workloads" = "t49-st2aaa", "3-extra" = "t49-st3aaa" }
  }
  expect_failures = [var.state_keys]
}

run "app_key_name_not_opaque" {
  command = plan
  variables {
    app_keys = { readonly = "readonly-app", repos = "t49-apprep", labels = "t49-applab", planning = "t49-applan" }
  }
  expect_failures = [var.app_keys]
}

run "app_keys_missing_an_app" {
  command = plan
  variables {
    app_keys = { readonly = "t49-apprdo", repos = "t49-apprep", labels = "t49-applab" }
  }
  expect_failures = [var.app_keys]
}


run "repo_id_not_digits" {
  command = plan
  variables {
    repo_id = "R_1001"
  }
  expect_failures = [var.repo_id]
}

run "owner_id_not_digits" {
  command = plan
  variables {
    owner_id = "tunnel49"
  }
  expect_failures = [var.owner_id]
}

run "org_id_with_prefix" {
  command = plan
  variables {
    org_id = "organizations/100000000001"
  }
  expect_failures = [var.org_id]
}

run "billing_account_lowercase" {
  command = plan
  variables {
    billing_account = "aaaaaa-bbbbbb-cccccc"
  }
  expect_failures = [var.billing_account]
}

run "units_folder_with_prefix" {
  command = plan
  variables {
    units_folder = "folders/300000000003"
  }
  expect_failures = [var.units_folder]
}
