# Scenario: A project taken out of the configuration
# (openspec/specs/unit-projects/spec.md.)
# Run 1 applies the stage with the test projects (test-projects.project-factory/). Run 2 applies the
# helper module set-units/, which writes the copy's config/gcp/project-factory/ with lab's trial taken out (lab
# still listed, with no project). Run 3 plans the stage again on run 1's state: that plan must
# fail. The Go test reads its message, which must name trial.

# Tackler's provider, stood in for, under the local name the stage gives the labels module.
# The test inputs: outputs bucket example-outputs, billing account 0A0A0A-1B1B1B-2C2C2C.
variables {
  outputs_bucket  = "example-outputs"
  billing_account = "0A0A0A-1B1B1B-2C2C2C"
}

# Google, stood in for: in each run of the stage (not the helper module's, which reads nothing),
# the stand-in tfvars/0-org-setup.auto.tfvars.json hands on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
mock_provider "google" {}

run "apply_with_the_test_projects" {
  command = apply

  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
  }
}

run "take_trial_out" {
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
      YAML
      "folders/lab/.config.yaml"   = ""
    }
  }
}

run "plan_without_trial" {
  command = plan

  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
  }
}
