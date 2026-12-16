# Scenario: A changed class changes the labels in place
# (openspec/specs/unit-projects/spec.md.)
# Run 1 applies stage 2 with the test projects (test-projects.project-factory/); run 2 applies the
# helper module set-units/, which writes the copy's config/gcp/project-factory/ with example's data class
# confidential (as id-kept.tftest.hcl); run 3 plans stage 2 again on run 1's state. The file
# checks the planned label; the Go test reads the plan (tofu test -verbose prints it): example
# updated in place, and nothing else changed.

# Tackler's provider, stood in for, under the local name the stage gives the labels module.
mock_provider "github" {
  alias = "labels"
}

mock_provider "github" {
  alias = "repos"
}

# The test inputs: owner tunnel49, the placeholder token none for every module, state bucket
# example-state, billing account 0A0A0A-1B1B1B-2C2C2C, seed project t49-seedaa (number
# 123456789012) and the image digest sha256: followed by 64 a.
variables {
  owner               = "tunnel49"
  token_labels        = "none"
  token_repos         = "none"
  state_bucket        = "example-state"
  billing_account     = "0A0A0A-1B1B1B-2C2C2C"
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  signin_image        = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
}

# Google, stood in for: in each run of the stage (not the helper module's, which reads nothing),
# the stand-in outputs/1-resman.json hands on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
mock_provider "google" {}

run "apply_with_the_test_projects" {
  command = apply

  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
  }

  # Every label's ID is 1, in each run of the stage (not the helper module's, which has no
  # labels): the stand-in provider would otherwise plan a new made-up ID for each label at
  # each plan, an update that is the stand-in's, not the stage's.
  override_resource {
    target = module.labels.github_label.this
    values = { id = "1" }
  }
}

run "make_example_confidential" {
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
        data_class: confidential
      YAML
      "folders/lab/.config.yaml"   = ""
      "folders/lab/trial.yaml"     = <<-YAML
        integrity_tier: sandbox
        data_class: public
      YAML
    }
  }
}

run "plan_with_example_confidential" {
  command = plan

  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
  }

  # Every label's ID is 1, in each run of the stage (not the helper module's, which has no
  # labels): the stand-in provider would otherwise plan a new made-up ID for each label at
  # each plan, an update that is the stand-in's, not the stage's.
  override_resource {
    target = module.labels.github_label.this
    values = { id = "1" }
  }

  assert {
    condition     = module.unit["weave"].projects["example"].labels["data-class"] == "confidential"
    error_message = "the plan does not give t49-weave-example the label data-class=confidential"
  }
}
