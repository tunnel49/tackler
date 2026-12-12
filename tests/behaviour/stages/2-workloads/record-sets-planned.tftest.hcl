# Scenario: Each listed record set is planned
# (openspec/specs/dns-records/spec.md.)
# Runs with the test zones (test-zones.dns.yaml). The plan's record sets are read as
# `tofu test -verbose` prints the plan (dns_records_test.go); the run only has to succeed.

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

run "each_listed_record_set_is_planned" {
  command = plan
}
