# Scenario: A record set without a lifetime gets an hour
# (openspec/specs/dns-records/spec.md.)
# Runs with the test zones (test-zones.dns.yaml), whose `@` TXT in example.net lists no lifetime.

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

run "a_record_set_without_a_lifetime_gets_an_hour" {
  command = plan

  assert {
    condition     = module.dns.records["example.net/@/TXT"].ttl == 3600
    error_message = "@ TXT in example.net, listed with no lifetime, is not planned with lifetime 3600"
  }
}
