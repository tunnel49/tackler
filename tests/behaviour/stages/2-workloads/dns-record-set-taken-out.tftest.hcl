# Scenario: A record set taken out is deleted, the others kept
# (openspec/specs/dns-records/spec.md.)
# Run 1 applies stage 2 with the test zones (test-zones.dns.yaml). Stage 2 reads its zones from
# config/gandi/dns.yaml with file(), not from an input, so run 2 applies the helper module
# set-dns/, which writes the copy's dns.yaml without example.net's `@` TXT. Run 3 plans stage 2
# again on run 1's state; the Go test reads its plan (tofu test -verbose prints it).

# Tackler's provider, stood in for, under the local name the stage gives the labels module.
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

  # Every label's ID is 1, in each run of the stage (not the helper module's, which has no
  # labels): the stand-in provider would otherwise plan a new made-up ID for each label at
  # each plan, an update that is the stand-in's, not the stage's.
  override_resource {
    target = module.labels.github_label.this
    values = { id = "1" }
  }
}

run "take_the_spf_record_set_out" {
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
      example.org:
        - name: www
          type: CNAME
          ttl: 600
          values:
            - www.example.net.
    YAML
  }
}

run "plan_without_the_spf_record_set" {
  command = plan

  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units\":{\"weave\":\"222222222222\"}}" }
  }

  # Every label's ID is 1, as in run 1.
  override_resource {
    target = module.labels.github_label.this
    values = { id = "1" }
  }
}
