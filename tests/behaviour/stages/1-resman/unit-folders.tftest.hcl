# Scenario: Each unit gets a folder inside units
# (openspec/changes/stage-1-unit-folders/specs/unit-folders/spec.md.)
# Runs with units weave and lab (weave-and-lab.units.yaml).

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

run "each_unit_gets_a_folder_inside_units" {
  command = plan

  assert {
    condition     = length(google_folder.unit) == 2
    error_message = "stage 1 does not plan exactly two folders for units weave and lab"
  }
  assert {
    condition     = toset([for f in google_folder.unit : f.display_name]) == toset(["weave", "lab"])
    error_message = "the unit folders' display names are not weave and lab"
  }
  assert {
    condition     = alltrue([for f in google_folder.unit : f.parent == "folders/111111111111"])
    error_message = "a unit folder is not planned directly inside the units folder (folders/111111111111)"
  }
}
