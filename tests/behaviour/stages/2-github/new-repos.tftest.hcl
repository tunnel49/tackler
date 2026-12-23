# Scenario: Only the repositories with create are planned to be created
# (openspec/specs/github-repo-settings/spec.md.)
# Runs with tackler-and-new.repos.yaml.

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

run "only_the_repositories_with_create_are_planned" {
  command = plan

  assert {
    condition     = toset(keys(module.repos.created)) == toset(["heddle", "shuttle"])
    error_message = "stage 2 does not plan to create exactly heddle and shuttle"
  }
  assert {
    condition = (
      module.repos.created["heddle"].name == "heddle" && module.repos.created["heddle"].visibility == "public" &&
      module.repos.created["heddle"].template == "loom-template"
    )
    error_message = "heddle is not planned public and from loom-template"
  }
  assert {
    condition = (
      module.repos.created["shuttle"].name == "shuttle" && module.repos.created["shuttle"].visibility == "private" &&
      module.repos.created["shuttle"].template == null
    )
    error_message = "shuttle is not planned private and without a template"
  }
  assert {
    condition     = toset(keys(module.repos.settings)) == toset(["tackler", "heddle", "shuttle"])
    error_message = "stage 2 does not plan the settings of all three repositories"
  }
}
