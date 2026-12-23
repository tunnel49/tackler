# Scenario: Only loom-e2e's ruleset is configured
# (openspec/specs/github-rulesets/spec.md.)
# Runs with the repository's config/github/rulesets.yaml.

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

run "only_loom_e2es_ruleset_is_configured" {
  command = plan

  assert {
    condition     = toset(keys(module.repos.rulesets)) == toset(["loom-e2e/loom-main"])
    error_message = "stage 2 does not plan exactly loom-e2e's ruleset loom-main"
  }
  assert {
    condition = alltrue([
      for r in module.repos.rulesets :
      r.repository == "loom-e2e" && r.name == "loom-main" && r.include == toset(["~DEFAULT_BRANCH"])
    ])
    error_message = "the ruleset is not planned for loom-e2e's default branch"
  }
  assert {
    condition = alltrue([
      for r in module.repos.rulesets :
      r.required_checks == tomap({ "ci" = 15368, "pr-title / pr-title" = 15368 })
    ])
    error_message = "the ruleset does not require exactly ci and pr-title / pr-title from GitHub Actions"
  }
}
