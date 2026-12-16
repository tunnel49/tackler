# Scenario: Every repository deletes merged branches
# (openspec/specs/github-repo-settings/spec.md.)
# Runs with the repository's config/github/repos.yaml.

# Tackler's provider, stood in for, under the local names the stage gives its GitHub modules.
mock_provider "github" {
  alias = "labels"
}

mock_provider "github" {
  alias = "repos"
}

# The test inputs: owner tunnel49, the placeholder token none for every module, state bucket
# example-state, billing account 0A0A0A-1B1B1B-2C2C2C, seed project t49-seedaa (number
# 123456789012) and the image digest sha256: followed by 64 a.
variables {
  owner               = "tunnel49"
  token_labels        = "none"
  token_repos         = "none"
  state_bucket        = "example-state"
  billing_account     = "0A0A0A-1B1B1B-2C2C2C"
  seed_project        = "t49-seedaa"
  seed_project_number = "123456789012"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  signin_image        = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
}

# Google, stood in for: the stand-in outputs/1-resman.json hands on the unit weave.
mock_provider "google" {}

override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\"}}" }
}

run "every_repository_deletes_merged_branches" {
  command = plan

  assert {
    condition     = toset(keys(module.repos.settings)) == toset(["tackler", "loom", "temple"])
    error_message = "stage 2 does not plan repository settings for exactly tackler, loom and temple"
  }
  assert {
    condition     = alltrue([for repo, s in module.repos.settings : s.repository == repo && s.delete_branch_on_merge == true])
    error_message = "a listed repository's settings are not planned with delete_branch_on_merge true"
  }
}
