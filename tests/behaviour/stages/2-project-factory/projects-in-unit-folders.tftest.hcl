# Scenario: Each listed project is planned in its unit's folder
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects (test-projects.project-factory/).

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

run "each_listed_project_is_planned_in_its_units_folder" {
  command = plan

  assert {
    condition = toset(flatten([for u in module.unit : [for p in values(u.projects) : "${p.name} in ${p.folder_id}"]])) == toset([
      "t49-weave-example in 222222222222",
      "t49-lab-trial in 333333333333",
    ]) && length(flatten([for u in module.unit : values(u.projects)])) == 2
    error_message = "the stage does not plan exactly t49-weave-example in folder 222222222222 and t49-lab-trial in folder 333333333333"
  }
  assert {
    condition     = alltrue(flatten([for u in module.unit : [for p in values(u.projects) : p.billing_account == "0A0A0A-1B1B1B-2C2C2C"]]))
    error_message = "a planned project is not linked to billing account 0A0A0A-1B1B1B-2C2C2C"
  }
}
