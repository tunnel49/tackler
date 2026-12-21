# Scenario: A display name of 30 characters is accepted
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects plus a project in weave whose display name is exactly 30
# characters long (thirty-characters.project-factory/): the plan succeeds and plans that project.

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

run "plan_with_a_display_name_of_30_characters" {
  command = plan

  assert {
    condition     = module.unit["weave"].projects["twenty-characters-ok"].name == "t49-weave-twenty-characters-ok"
    error_message = "the plan does not plan t49-weave-twenty-characters-ok"
  }
}
