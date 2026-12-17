# Scenario: Main's unit lists no project
# (openspec/specs/unit-projects/spec.md.)
# Runs with the repository's config/gcp/project-factory/. The Go test reads the plan (tofu test
# -verbose prints it): it adds nothing.

mock_provider "google" {}

# The test inputs: state bucket example-state, billing account 0A0A0A-1B1B1B-2C2C2C.
variables {
  state_bucket    = "example-state"
  billing_account = "0A0A0A-1B1B1B-2C2C2C"
}

# The stand-in outputs/1-resman.json, handing on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
}

run "mains_unit_lists_no_project" {
  command = plan
}
