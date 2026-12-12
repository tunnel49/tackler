# Scenario: A name that doesn't fit is refused
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects plus a project named Example in weave (upper-name.units.yaml), and
# again plus one whose display name is 31 characters long (long-name.units.yaml); the Go test
# checks that each time the plan fails naming weave and that project.

mock_provider "github" {
  alias = "labels"
}

# The stand-in Gandi provider, under the configuration the dns module gets.
mock_provider "gandi" {
  alias = "dns"
}

mock_provider "google" {}

# The test inputs: owner tunnel49, the placeholder token none for every module and for Gandi,
# state bucket example-state and billing account 0A0A0A-1B1B1B-2C2C2C.
variables {
  owner           = "tunnel49"
  token_labels    = "none"
  token_gandi     = "none"
  state_bucket    = "example-state"
  billing_account = "0A0A0A-1B1B1B-2C2C2C"
}

# The stand-in outputs/1-resman.json, handing on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
}

run "plan_with_a_name_that_does_not_fit" {
  command = plan
}
