# Scenario: A key taken out of the configuration
# (openspec/specs/unit-projects/spec.md.)
# Run 1 applies the stage with the test projects plus a key (keys.project-factory/: weave's
# example lists key ring vault with key files). Run 2 applies the helper module set-units/, which
# writes the copy's config/gcp/project-factory/ with the key taken out (example's key ring
# vault lists no key). Run 3 plans the stage again on run 1's state: that plan must fail. The Go test reads its
# message, which must name files.

mock_provider "google" {}

# The test inputs: outputs bucket example-outputs, billing account 0A0A0A-1B1B1B-2C2C2C.
variables {
  outputs_bucket  = "example-outputs"
  billing_account = "0A0A0A-1B1B1B-2C2C2C"
}

run "apply_with_the_key" {
  command = apply

  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
  }
}

run "take_the_key_out" {
  command = apply

  module {
    source = "./tests/set-units"
  }

  variables {
    files = {
      "folders/weave/.config.yaml" = ""
      "folders/weave/example.yaml" = <<-YAML
        services:
        - run.googleapis.com
        - storage.googleapis.com
        integrity_tier: product
        data_class: internal
        kms:
          keyrings:
            vault:
              location: europe-north1
      YAML
      "folders/lab/.config.yaml"   = ""
      "folders/lab/trial.yaml"     = <<-YAML
        integrity_tier: sandbox
        data_class: public
      YAML
    }
  }
}

run "plan_without_the_key" {
  command = plan

  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
  }
}
