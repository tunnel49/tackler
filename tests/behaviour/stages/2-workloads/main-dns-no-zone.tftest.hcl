# Scenario: Main's configuration manages no zone
# (openspec/specs/dns-records/spec.md.)
# Runs with the repository's config/gandi/dns.yaml (and its labels and units). The Go test reads
# the plan (tofu test -verbose prints it): its only addition is the repository's label.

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

# The stand-in outputs/1-resman.json, handing on the unit weave.
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\"}}" }
}

run "mains_configuration_manages_no_zone" {
  command = plan

  assert {
    condition     = length(module.dns.records) == 0
    error_message = "stage 2 plans a record set with main's configuration, which lists no zone"
  }
}
