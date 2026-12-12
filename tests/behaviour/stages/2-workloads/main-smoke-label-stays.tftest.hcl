# Scenario: Main's smoke label stays
# (openspec/changes/stage-2-labels/specs/github-labels/spec.md.)
# Runs with the repository's config/github/labels.yaml.

# Tackler's provider, stood in for, under the local name the stage gives the labels module.
mock_provider "github" {
  alias = "labels"
}

# The test inputs: owner tunnel49 and the placeholder token none for the labels module.
variables {
  owner        = "tunnel49"
  token_labels = "none"
}

run "mains_smoke_label_stays" {
  command = plan

  assert {
    condition     = length(module.labels.github_label.this) == 1
    error_message = "stage 2 does not plan exactly one label with the repository's config/github/labels.yaml"
  }
  assert {
    condition = anytrue([
      for l in module.labels.github_label.this :
      l.repository == "tackler" && l.name == "tackler:smoke" && l.color == "c5def5" && l.description == "Created by tackler's first apply; safe to delete"
    ])
    error_message = "tackler:smoke is not planned in tackler with colour c5def5 and description \"Created by tackler's first apply; safe to delete\""
  }
}
