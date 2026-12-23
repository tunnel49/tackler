# Scenario: No warning when stage 0 has handed on every unit
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects (test-projects.project-factory/) and a stand-in tfvars/0-org-setup.auto.tfvars.json that
# hands on both units. In a plan a failed check block is a warning, but tofu test fails the run
# with it: the run expects no failure, so it passes only if the check that names a unit not yet
# handed on (check.units_handed_on) holds.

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

run "plan_with_every_unit_handed_on" {
  command = plan
}
