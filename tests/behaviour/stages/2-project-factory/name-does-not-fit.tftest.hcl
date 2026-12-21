# Scenario: A name that doesn't fit is refused
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects plus a project named Example in weave (upper-name.project-factory/), and
# again plus one whose display name is 31 characters long (long-name.project-factory/); the Go test
# checks that each time the plan fails naming weave and that project.

mock_provider "google" {}

# The test inputs: outputs bucket example-outputs, billing account 0A0A0A-1B1B1B-2C2C2C.
variables {
  outputs_bucket  = "example-outputs"
  billing_account = "0A0A0A-1B1B1B-2C2C2C"
}

# The stand-in tfvars/0-org-setup.auto.tfvars.json, handing on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
}

run "plan_with_a_name_that_does_not_fit" {
  command = plan
}
