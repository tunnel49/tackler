# Scenario: A zone listed with no record set still gets the marker
# (openspec/specs/dns-records/spec.md.)
# Runs with a configuration listing only zone example.net, with no record set
# (bare-zone.dns.yaml).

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

run "a_zone_listed_with_no_record_set_still_gets_the_marker" {
  command = plan

  # Exactly one record set: the marker in example.net.
  assert {
    condition     = length(module.dns.records) == 0
    error_message = "a record set other than the marker is planned for a zone listed with no record set"
  }
  assert {
    condition     = keys(module.dns.markers) == ["example.net"]
    error_message = "the markers planned are not exactly one, in example.net"
  }
}
