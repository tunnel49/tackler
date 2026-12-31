# Scenario: The repositories' environments are configured
# (openspec/specs/github-environments/spec.md.)
# Runs with the repository's config/github/environments.yaml. That each is as its description says is
# checked by TestTheLiveEnvironmentsAreImportedUnchanged.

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

run "the_repositories_environments_are_configured" {
  command = plan

  assert {
    condition = toset(keys(module.repos.environments)) == toset([
      "tackler/plan", "tackler/apply", "tackler/app-import",
      "loom/repo-setup", "loom/planning", "loom/readonly", "loom/github-pages",
      "loom/prepare", "loom/act", "loom/finalize", "loom/build",
    ])
    error_message = "stage 2 does not plan exactly the environments of tackler and loom that the configuration lists"
  }
  assert {
    condition     = alltrue([for key, e in module.repos.environments : key == "${e.repository}/${e.name}"])
    error_message = "an environment is not planned for its own repository and name"
  }
  assert {
    condition     = alltrue([for key, e in module.repos.environments : e.branches == toset(["main"]) if key != "tackler/plan"])
    error_message = "an environment other than tackler's plan is open to more than main"
  }
  assert {
    condition     = module.repos.environments["tackler/plan"].branches == null
    error_message = "not every branch may use tackler's environment plan"
  }
}
