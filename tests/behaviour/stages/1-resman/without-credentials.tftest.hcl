# Scenario: The stage tests run without credentials
# (openspec/changes/stage-1-unit-folders/specs/stage-code/spec.md.)
# The Go test runs this with no Google credential in tofu's environment.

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

# Stand-in value: under mock_provider a folder's name is random; the repository's unit weave
# gets the name the provider returns.
override_resource {
  target = google_folder.unit["weave"]
  values = { name = "folders/222222222222" }
}

run "stage_1_is_planned_without_credentials" {
  command = plan

  assert {
    condition     = length([for g in google_folder_iam_member.unit : { member = g.member, role = g.role, on = g.folder }]) > 0
    error_message = "stage 1 plans no grant"
  }
}
