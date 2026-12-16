# Scenario: Stage 1 plans what it planned before the move
# Scenario: The repository's configuration is read whole
# (openspec/changes/config-fast-dataset/specs/stage-code/spec.md.)
# Runs with the repository's config/gcp/. The Go test reads the run's plan (`tofu test -json
# -verbose`) and compares its planned objects, by address and configured values, with those
# recorded before the configuration moved into FAST's dataset layout (before-move.plan.json;
# design.md of config-fast-dataset, Decision 5).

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

run "whole" {
  command = plan
}
