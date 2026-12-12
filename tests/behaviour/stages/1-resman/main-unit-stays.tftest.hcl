# Scenario: Main's unit stays
# (openspec/changes/stage-1-unit-folders/specs/unit-folders/spec.md.)
# Runs with the repository's config/gcp/units.yaml.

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

run "mains_unit_stays" {
  command = plan

  assert {
    condition     = contains([for f in google_folder.unit : f.display_name if f.parent == "folders/111111111111"], "weave")
    error_message = "no folder with display name weave is planned inside folders/111111111111 with the repository's config/gcp/units.yaml"
  }
}
