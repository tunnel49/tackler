# Scenario: A class outside the allowed values is refused
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects but trial's integrity tier critical (critical-tier.project-factory/), and
# again with its data class secret (secret-class.project-factory/); the Go test checks that each time
# the plan fails naming lab and trial.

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

run "plan_with_a_class_outside_the_allowed_values" {
  command = plan
}
