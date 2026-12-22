# Scenario: The Weave project is configured
# (openspec/specs/github-projects/spec.md.)
# Runs with the repository's config/github/projects.yaml.

# Tackler's provider, stood in for, under the local names the stage gives its GitHub modules.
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

run "the_weave_project_is_configured" {
  command = plan

  assert {
    condition     = toset([for p in module.planning.projects : p.number]) == toset([2])
    error_message = "stage 2 does not plan exactly project number 2"
  }
  assert {
    condition = alltrue([
      for p in module.planning.projects :
      p.title == "Weave" && p.short_description == "Planning across loom and the product repos"
    ])
    error_message = "project 2 is not planned titled Weave, with its short description"
  }
}
