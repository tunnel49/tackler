# Scenario: A dataset file that isn't a YAML mapping is refused
# (openspec/changes/config-fast-dataset/specs/stage-code/spec.md.)
# Planned with the repository's dataset but folders/weave/.config.yaml replaced (the Go test
# plants not-yaml.yaml, then a-list.yaml). The run must fail; the Go test reads its message,
# which names the file, and a failed plan plans nothing.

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

run "file_not_a_mapping_is_refused" {
  command = plan
}
