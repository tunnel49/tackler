# The planning scenario of this stage for ci's plan comparison (spec plan-compare, Requirement
# "ci compares each stage's plan with the merge base's"; change ci-plan-compare): ci plans the
# stage with this file at a pull request's merge base and at its head, and compares the planned
# objects. Stand-in providers and the test inputs: no call to Google Cloud or GitHub. Kept to
# what any version of the stage needs, so it fits the merge base too.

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

run "whole" {
  command = plan
}
