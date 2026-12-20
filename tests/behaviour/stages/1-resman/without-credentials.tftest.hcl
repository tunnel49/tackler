# Scenario: The stage tests run without credentials
# (openspec/specs/stage-code/spec.md.)
# The Go test runs this with no Google credential in tofu's environment.

mock_provider "google" {}

# The test inputs: state bucket example-state.
variables {
  state_bucket = "example-state"
}

# The stand-in outputs/0-bootstrap.json, handing on the units folder 111111111111 and the unit
# folder 222222222222 (weave).
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\"},\"units_folder\":\"111111111111\"}" }
}

run "stage_1_is_planned_without_credentials" {
  command = plan

  assert {
    condition     = google_storage_bucket_object.outputs.name == "outputs/1-resman.json"
    error_message = "stage 1 plans no handed-on object outputs/1-resman.json"
  }
}
