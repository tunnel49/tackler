# Scenario: The same name and type in another letter case is refused
# (openspec/specs/dns-records/spec.md.)
# Runs with the test zones plus a second WWW a entry in example.net (twice-other-case.dns.yaml);
# the Go test checks that the plan fails naming example.net, www and A, in any letter case.

mock_provider "github" {
  alias = "labels"
}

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

# The stand-in outputs/1-resman.json, handing on the unit weave.
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\"}}" }
}

run "plan_with_www_a_twice_in_another_case" {
  command = plan
}
