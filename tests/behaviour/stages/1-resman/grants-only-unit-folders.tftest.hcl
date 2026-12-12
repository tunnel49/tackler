# Scenario: Stage 1 grants nothing outside unit folders
# (openspec/changes/stage-1-unit-folders/specs/unit-folders/spec.md.)
# Runs with units weave and lab (weave-and-lab.units.yaml). The grants are read by address:
# google_folder_iam_member.unit is stage 1's only grant resource, which unit_folders_test.go
# checks in the code, since `tofu test` can't list every planned object.

mock_provider "google" {}

# The test inputs: seed project example-seed and state bucket example-state.
variables {
  seed_project = "example-seed"
  state_bucket = "example-state"
}

# The stand-in outputs/0-bootstrap.json, handing on the units folder 111111111111.
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units_folder\":\"111111111111\"}" }
}

# Stand-in values: the unit folders get the names the provider returns.
override_resource {
  target = google_folder.unit["weave"]
  values = { name = "folders/222222222222" }
}
override_resource {
  target = google_folder.unit["lab"]
  values = { name = "folders/333333333333" }
}

run "stage_1_grants_nothing_outside_unit_folders" {
  command = plan

  assert {
    condition     = length(google_folder_iam_member.unit) > 0
    error_message = "stage 1 plans no grant on a unit folder: the check would read nothing"
  }
  assert {
    condition     = alltrue([for g in google_folder_iam_member.unit : contains(["folders/222222222222", "folders/333333333333"], g.folder)])
    error_message = "a planned grant is on an object other than the unit folders weave (folders/222222222222) and lab (folders/333333333333)"
  }
  assert {
    condition     = alltrue([for g in google_folder_iam_member.unit : g.member == "serviceAccount:tackler-workloads-rw@example-seed.iam.gserviceaccount.com"])
    error_message = "a planned grant names someone other than tackler-workloads-rw@example-seed.iam.gserviceaccount.com"
  }
}
