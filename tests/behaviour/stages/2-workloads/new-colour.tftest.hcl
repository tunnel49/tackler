# Scenario: A new colour updates the label in place
# (openspec/specs/github-labels/spec.md.)
# Run 1 applies stage 2 with the test labels (tackler-and-loom.labels.yaml). Stage 2 reads its
# labels from config/github/labels.yaml with file(), not from an input, so run 2 applies the
# helper module set-labels/, which writes the copy's labels.yaml with tackler:smoke's colour
# ff0000. Run 3 plans stage 2 again on run 1's state; the Go test reads its plan (tofu test
# -verbose prints it).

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
# the stand-in outputs/1-resman.json hands on the unit weave.
mock_provider "google" {}

run "apply_with_the_test_labels" {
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

run "change_the_smoke_colour" {
  command = apply

  module {
    source = "./tests/set-labels"
  }

  variables {
    labels = <<-YAML
      tackler:
        "tackler:smoke":
          color: "ff0000"
          description: "Proves the path"
        "tackler:other":
          color: "1d76db"
      loom:
        "loom:test":
          color: "fbca04"
          description: "A test label"
    YAML
  }
}

run "plan_with_the_new_colour" {
  command = plan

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

  assert {
    condition     = module.labels.labels["tackler/tackler:smoke"].color == "ff0000"
    error_message = "the plan does not read tackler:smoke's new colour ff0000"
  }
}
