# Scenario: The listed APIs are turned on
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects (test-projects.project-factory/): weave's example lists
# run.googleapis.com and storage.googleapis.com, lab's trial lists none. The Go test reads the
# plan (tofu test -verbose prints it).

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

run "the_listed_apis_are_turned_on" {
  command = plan
}
