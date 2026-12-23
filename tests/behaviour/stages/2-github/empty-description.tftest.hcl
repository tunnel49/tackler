# Scenario: A label without a description gets an empty one
# (openspec/specs/github-labels/spec.md.)
# Runs with the test labels (tackler-and-loom.labels.yaml), where tackler:other lists no
# description.

# Tackler's provider, stood in for, under the local name the stage gives the labels module.
mock_provider "github" {
  alias = "labels"
}

mock_provider "github" {
  alias = "repos"
}

mock_provider "github" {
  alias = "planning"
}

# The test inputs: owner tunnel49, the placeholder token none for every module, seed project
# t49-seedaa (number 123456789012) and the image digest sha256: followed by 64 a.
variables {
  owner               = "tunnel49"
  token_labels        = "none"
  token_repos         = "none"
  token_planning      = "none"
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  signin_image        = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
}

# Google, stood in for.
mock_provider "google" {}

run "a_label_without_a_description_gets_an_empty_one" {
  command = plan

  assert {
    condition     = module.labels.labels["tackler/tackler:other"].description == ""
    error_message = "tackler:other is not planned in tackler with the description \"\""
  }
}
