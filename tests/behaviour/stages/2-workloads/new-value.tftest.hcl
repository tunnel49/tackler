# Scenario: A new value updates the record set in place
# (openspec/specs/dns-records/spec.md.)
# Run 1 applies stage 2 with the test zones (test-zones.dns.yaml). Stage 2 reads its zones from
# config/gandi/dns.yaml with file(), not from an input, so run 2 applies the helper module
# set-dns/, which writes the copy's dns.yaml with 192.0.2.12 added to www A in example.net.
# Run 3 plans stage 2 again on run 1's state; the Go test reads its plan (tofu test -verbose
# prints it).

mock_provider "github" {
  alias = "labels"
}

# The stand-in Gandi provider, under the configuration the dns module gets.
mock_provider "gandi" {
  alias = "dns"
}

# The test inputs: owner tunnel49, the placeholder token none for every module and for Gandi,
# state bucket example-state and billing account 0A0A0A-1B1B1B-2C2C2C.
variables {
  owner           = "tunnel49"
  token_labels    = "none"
  token_gandi     = "none"
  state_bucket    = "example-state"
  billing_account = "0A0A0A-1B1B1B-2C2C2C"
}

# Google, stood in for: in each run of the stage (not the helper module's, which reads nothing),
# the stand-in outputs/1-resman.json hands on the unit weave.
mock_provider "google" {}

run "apply_with_the_test_zones" {
  command = apply

  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units\":{\"weave\":\"222222222222\"}}" }
  }

  # Every label's and record set's ID is 1, in each run of the stage: the stand-in providers
  # would otherwise plan a new made-up ID at each plan, an update that is the stand-in's, not
  # the stage's.
  override_resource {
    target = module.labels.github_label.this
    values = { id = "1" }
  }
  override_resource {
    target = module.dns.gandi_livedns_record.this
    values = { id = "1" }
  }
  override_resource {
    target = module.dns.gandi_livedns_record.marker
    values = { id = "1" }
  }
}

run "add_a_value_to_www_a" {
  command = apply

  module {
    source = "./tests/set-dns"
  }

  variables {
    dns = <<-YAML
      example.net:
        - name: www
          type: A
          ttl: 300
          values:
            - 192.0.2.10
            - 192.0.2.11
            - 192.0.2.12
        - name: "@"
          type: TXT
          values:
            - "\"v=spf1 -all\""
      example.org:
        - name: www
          type: CNAME
          ttl: 600
          values:
            - www.example.net.
    YAML
  }
}

run "plan_with_the_new_value" {
  command = plan

  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units\":{\"weave\":\"222222222222\"}}" }
  }

  # As in run 1: every ID is 1.
  override_resource {
    target = module.labels.github_label.this
    values = { id = "1" }
  }
  override_resource {
    target = module.dns.gandi_livedns_record.this
    values = { id = "1" }
  }
  override_resource {
    target = module.dns.gandi_livedns_record.marker
    values = { id = "1" }
  }
}
