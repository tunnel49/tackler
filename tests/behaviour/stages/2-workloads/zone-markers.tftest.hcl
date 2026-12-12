# Scenario: Each listed zone gets the marker
# (openspec/specs/dns-records/spec.md.)
# Runs with the test zones (test-zones.dns.yaml): example.net and example.org.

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

run "each_listed_zone_gets_the_marker" {
  command = plan

  # One marker per zone, keyed by its zone: once each, and in no other zone.
  assert {
    condition     = toset(keys(module.dns.markers)) == toset(["example.net", "example.org"])
    error_message = "the markers planned are not exactly one in example.net and one in example.org"
  }
  assert {
    condition = alltrue([
      for zone, m in module.dns.markers : (
        m.zone == zone &&
        m.name == "_tackler" &&
        m.type == "TXT" &&
        m.ttl == 3600 &&
        m.values == toset(["\"managed-by=tackler repo=tunnel49/tackler\""])
      )
    ])
    error_message = "a zone's marker is not _tackler TXT with lifetime 3600 and exactly the value \"managed-by=tackler repo=tunnel49/tackler\""
  }
}
