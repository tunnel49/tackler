# Scenario: Stage 2's read-only identity gets no role on a unit folder
# (openspec/changes/stage-1-unit-folders/specs/unit-folders/spec.md.)
# Runs with units weave and lab (weave-and-lab.units.yaml). The grants are read by address:
# google_folder_iam_member.unit is stage 1's only grant resource, which
# TestStage1GrantsNothingOutsideUnitFolders checks in the code.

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

run "stage_2s_read_only_identity_gets_no_role_on_a_unit_folder" {
  command = plan

  assert {
    condition     = length(google_folder_iam_member.unit) > 0
    error_message = "stage 1 plans no grant on a unit folder: the check would read nothing"
  }
  assert {
    condition     = length([for g in google_folder_iam_member.unit : g.member if can(regex("tackler-(workloads|resman|bootstrap)-ro@", g.member))]) == 0
    error_message = "a planned grant names tackler-workloads-ro, tackler-resman-ro or tackler-bootstrap-ro"
  }
}
