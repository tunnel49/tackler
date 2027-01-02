# Scenario: Every repository has no wiki and every merge method, and only loom, dialekt and weave have auto-merge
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

run "every_repository_has_no_wiki_and_every_merge_method_and_only_loom_dialekt_and_weave_have_auto_merge" {
  command = plan

  assert {
    condition     = toset(keys(module.repos.settings)) == toset(["tackler", "loom", "temple", "weave", "starling", "dialekt", "samples"])
    error_message = "stage 2 does not plan repository settings for exactly tackler, loom, temple, weave, starling, dialekt and samples"
  }
  assert {
    condition     = alltrue([for s in module.repos.settings : s.has_wiki == false])
    error_message = "a listed repository is not planned with its wiki off"
  }
  assert {
    condition     = alltrue([for name, s in module.repos.settings : s.allow_auto_merge == contains(["loom", "dialekt", "weave"], name)])
    error_message = "auto-merge is not planned on for loom, dialekt and weave and off for every other listed repository"
  }
  assert {
    condition     = alltrue([for s in module.repos.settings : s.allow_squash_merge && s.allow_merge_commit && s.allow_rebase_merge])
    error_message = "a listed repository is not planned with squash, merge and rebase merges allowed"
  }
}
