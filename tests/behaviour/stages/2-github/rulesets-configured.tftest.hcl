# Scenario: The repositories' rulesets are configured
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

run "the_repositories_rulesets_are_configured" {
  command = plan

  assert {
    condition = toset(keys(module.repos.rulesets)) == toset([
      "tackler/main", "loom-e2e/loom-main", "loom/loom-main", "loom/backup", "temple/loom-main", "temple/backup",
      "dialekt/loom-main", "weave/main", "starling/main", "samples/main",
    ])
    error_message = "stage 2 does not plan exactly the rulesets of tackler, loom-e2e, loom, temple, dialekt, weave, starling and samples"
  }
  assert {
    condition = alltrue([
      for key, r in module.repos.rulesets :
      key == "${r.repository}/${r.name}" && length(r.exclude) == 0 &&
      r.include == toset([r.name == "backup" ? "refs/heads/backup/*" : "~DEFAULT_BRANCH"])
    ])
    error_message = "a ruleset is not planned for its repository's own branches"
  }
  assert {
    condition = { for key, r in module.repos.rulesets : key => r.required_checks if length(r.required_checks) > 0 } == {
      "tackler/main"       = tomap({ "ci" = 15368, "plan" = 15368, "pr-title / pr-title" = 15368 })
      "loom-e2e/loom-main" = tomap({ "ci" = 15368, "pr-title / pr-title" = 15368 })
      "loom/loom-main"     = tomap({ "ci" = 15368, "pr-title" = 15368 })
      "temple/loom-main"   = tomap({ "ci" = 15368, "pr-title / pr-title" = 15368 })
      "dialekt/loom-main"  = tomap({ "ci" = 15368, "pr-title / pr-title" = 15368 })
      "weave/main"         = tomap({ "pr-title / pr-title" = 15368 })
    }
    error_message = "a default branch's ruleset does not require exactly its checks, each from its App"
  }
  assert {
    condition     = toset([for key, r in module.repos.rulesets : key if r.require_up_to_date == true]) == toset(["tackler/main"])
    error_message = "a ruleset other than tackler's requires an up-to-date branch, or tackler's does not"
  }
  assert {
    condition = { for key, r in module.repos.rulesets : key => r.merge_queue if r.name != "backup" } == {
      for key in ["tackler/main", "loom/loom-main", "loom-e2e/loom-main", "temple/loom-main", "dialekt/loom-main", "weave/main", "starling/main", "samples/main"] :
      key => key == "tackler/main" ? null : {
        merge_method                      = "SQUASH"
        grouping_strategy                 = "ALLGREEN"
        max_entries_to_build              = 5
        max_entries_to_merge              = 5
        min_entries_to_merge              = 1
        min_entries_to_merge_wait_minutes = 0
        check_response_timeout_minutes    = 30
      }
    }
    error_message = "a default branch other than tackler's does not have exactly the merge queue, or tackler's has one"
  }
  assert {
    condition = alltrue([
      for r in module.repos.rulesets :
      r.name == "backup"
      ? r.rules == toset(["deletion", "update"]) && length(r.required_checks) == 0
      : length(r.rules) == 0
    ])
    error_message = "a backup does not hold exactly deletion and update, or a default branch's ruleset holds another rule"
  }
}
