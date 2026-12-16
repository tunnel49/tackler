# Scenario: A folder inside a unit is refused
# (openspec/changes/config-fast-dataset/specs/unit-folders/spec.md.)
# Runs with units weave and lab plus a file folders/lab/dev/.config.yaml
# (datasets/folder-in-lab/). The run must fail; the Go test reads its message, which names the
# file, and a failed plan plans nothing.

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

run "folder_in_unit_is_refused" {
  command = plan
}
