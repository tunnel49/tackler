# Scenario: A label without a description gets an empty one
# (openspec/changes/stage-2-labels/specs/github-labels/spec.md.)
# Runs with the test labels (tackler-and-loom.labels.yaml), where tackler:other lists no
# description.

# Tackler's provider, stood in for, under the local name the stage gives the labels module.
mock_provider "github" {
  alias = "labels"
}

# The test inputs: owner tunnel49 and the placeholder token none for the labels module.
variables {
  owner        = "tunnel49"
  token_labels = "none"
}

run "a_label_without_a_description_gets_an_empty_one" {
  command = plan

  assert {
    condition     = module.labels.labels["tackler/tackler:other"].description == ""
    error_message = "tackler:other is not planned in tackler with the description \"\""
  }
}
