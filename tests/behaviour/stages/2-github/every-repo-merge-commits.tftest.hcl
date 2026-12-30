# Scenario: Every repository's merge commits take the pull request's title and description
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

run "every_repositorys_merge_commits_take_the_pull_requests_title_and_description" {
  command = plan

  assert {
    condition     = toset(keys(module.repos.settings)) == toset(["tackler", "loom", "loom-e2e", "temple", "weave", "starling", "dialekt", "samples"])
    error_message = "stage 2 does not plan repository settings for exactly tackler, loom, loom-e2e, temple, weave, starling, dialekt and samples"
  }
  assert {
    condition = alltrue([for s in module.repos.settings :
      s.squash_merge_commit_title == "PR_TITLE" && s.squash_merge_commit_message == "PR_BODY" &&
      s.merge_commit_title == "PR_TITLE" && s.merge_commit_message == "PR_BODY"
    ])
    error_message = "a listed repository's merge commits are not planned with PR_TITLE and PR_BODY"
  }
}
