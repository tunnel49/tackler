# Scenario: Each configured repository's settings are planned
# (openspec/specs/github-repo-settings/spec.md.)
# Runs with the test repositories (tackler-and-loom.repos.yaml).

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

run "each_configured_repositorys_settings_are_planned" {
  command = plan

  assert {
    condition     = toset(keys(module.repos.settings)) == toset(["tackler", "loom"])
    error_message = "stage 2 does not plan repository settings for exactly tackler and loom"
  }
  assert {
    condition = (
      module.repos.settings["tackler"].repository == "tackler" && module.repos.settings["tackler"].delete_branch_on_merge == true &&
      module.repos.settings["loom"].repository == "loom" && module.repos.settings["loom"].delete_branch_on_merge == false
    )
    error_message = "tackler is not planned with delete_branch_on_merge true and loom with false"
  }
  # Each sets only its repository and delete_branch_on_merge, besides the ID the provider computes.
  assert {
    condition     = alltrue([for s in module.repos.settings : toset(keys(s)) == toset(["id", "repository", "delete_branch_on_merge"])])
    error_message = "planned repository settings set something other than their repository and delete_branch_on_merge"
  }
}
