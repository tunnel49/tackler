# Scenario: Only Loom's repositories have the topic loom
# (openspec/specs/github-repo-settings/spec.md.)
# Runs with the repository's config/github/repos.yaml.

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

run "only_looms_repositories_have_the_topic_loom" {
  command = plan

  assert {
    condition     = toset(keys(module.repos.settings)) == toset(["tackler", "loom", "loom-e2e", "temple", "weave", "starling", "dialekt", "samples"])
    error_message = "stage 2 does not plan repository settings for exactly tackler, loom, loom-e2e, temple, weave, starling, dialekt and samples"
  }
  assert {
    condition     = alltrue([for r in ["loom", "loom-e2e", "temple"] : module.repos.settings[r].topics == toset(["loom"])])
    error_message = "loom's, loom-e2e's or temple's settings are not planned with the topic loom only"
  }
  assert {
    condition     = alltrue([for r in ["tackler", "weave", "starling", "dialekt", "samples"] : try(length(module.repos.settings[r].topics) == 0, false)])
    error_message = "tackler's, weave's, starling's, dialekt's or samples' settings are not planned with topics empty"
  }
}
