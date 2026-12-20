# Scenario: The unit folders' IDs are handed on
# (openspec/specs/unit-folders/spec.md.)
# Stage 1's handed-on object is google_storage_bucket_object.outputs (outputs/1-resman.json), as
# stage 0's is google_storage_bucket_object.handed_on (outputs/0-bootstrap.json); stage 1's
# data.google_storage_bucket_object_content.handed_on is what it reads from stage 0.

mock_provider "google" {}

# The test inputs: state bucket example-state.
variables {
  state_bucket = "example-state"
}

# The stand-in outputs/0-bootstrap.json, handing on the units folder 111111111111 and the unit
# folders 222222222222 (weave) and 333333333333 (lab).
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"lab\":\"333333333333\",\"weave\":\"222222222222\"},\"units_folder\":\"111111111111\"}" }
}

run "the_unit_folders_ids_are_handed_on" {
  command = plan

  assert {
    condition     = try(google_storage_bucket_object.outputs.bucket == "example-state" && google_storage_bucket_object.outputs.name == "outputs/1-resman.json", false)
    error_message = "stage 1 plans no object outputs/1-resman.json in the state bucket example-state (google_storage_bucket_object.outputs)"
  }
  assert {
    condition     = try(google_storage_bucket_object.outputs.content_type == "application/json", false)
    error_message = "the handed-on object outputs/1-resman.json is not planned with content type application/json"
  }
  assert {
    condition     = try(nonsensitive(google_storage_bucket_object.outputs.content) == "{\"units\":{\"lab\":\"333333333333\",\"weave\":\"222222222222\"}}", false)
    error_message = "the handed-on object's content is not exactly {\"units\":{\"lab\":\"333333333333\",\"weave\":\"222222222222\"}}"
  }
}
