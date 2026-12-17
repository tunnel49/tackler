# Scenario: The stage tests run without credentials
# (openspec/specs/stage-code/spec.md.)
# The Go test runs this with no Google credential in tofu's environment.

mock_provider "google" {}

# The test inputs: state bucket example-state.
variables {
  state_bucket = "example-state"
}

# The stand-in outputs/0-bootstrap.json, handing on the units folder 111111111111.
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units_folder\":\"111111111111\"}" }
}

# Stand-in value: under mock_provider a folder's name is random; the repository's unit weave
# gets the name the provider returns.
override_resource {
  target = google_folder.unit["weave"]
  values = { name = "folders/222222222222" }
}

run "stage_1_is_planned_without_credentials" {
  command = plan

  assert {
    condition     = length(google_folder.unit) > 0
    error_message = "stage 1 plans no unit folder"
  }
}
