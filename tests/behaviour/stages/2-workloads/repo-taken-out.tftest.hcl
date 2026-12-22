# Scenario: A repository taken out is destroyed in the plan, the others kept
# (openspec/specs/github-repo-settings/spec.md.)
# Runs with the test repositories (tackler-and-loom.repos.yaml); the helper module set-repos/
# writes the stage copy's config/github/repos.yaml between the apply and the plan.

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

run "apply_with_the_test_repositories" {
  command = apply

  # Every label's and repository settings' ID is 1, in each run of the stage: the stand-in
  # provider would otherwise plan a new made-up ID at each plan, an update that is the
  # stand-in's, not the stage's.
  override_resource {
    target = module.labels.github_label.this
    values = { id = "1" }
  }
  override_resource {
    target = module.repos.github_repository_settings.this
    values = { id = "1" }
  }
}

run "change_the_repositories" {
  command = apply

  module {
    source = "./tests/set-repos"
  }

  variables {
    repos = <<-YAML
      tackler:
        delete_branch_on_merge: true
    YAML
  }
}

run "plan_without_loom" {
  command = plan

  override_resource {
    target = module.labels.github_label.this
    values = { id = "1" }
  }
  override_resource {
    target = module.repos.github_repository_settings.this
    values = { id = "1" }
  }

  assert {
    condition     = toset(keys(module.repos.settings)) == toset(["tackler"])
    error_message = "the plan does not keep exactly tackler's settings"
  }
}
