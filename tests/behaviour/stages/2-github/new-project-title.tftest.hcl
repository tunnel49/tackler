# Scenario: A new title updates in place
# (openspec/specs/github-projects/spec.md.)
# Runs with the test projects (board-and-plain.projects.yaml); the helper module set-projects/
# writes the stage copy's config/github/projects.yaml between the apply and the plan.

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

run "apply_with_the_test_projects" {
  command = apply

  # Every object's ID is 1, in each run of the stage (as setting-turned-off.tftest.hcl says).
  override_resource {
    target = module.labels.github_label.this
    values = { id = "1" }
  }
  override_resource {
    target = module.repos.github_repository_settings.this
    values = { id = "1" }
  }
  override_resource {
    target = module.planning.github_project.this
    values = { id = "1" }
  }
}

run "change_the_projects" {
  command = apply

  module {
    source = "./tests/set-projects"
  }

  variables {
    projects = <<-YAML
      board:
        number: 7
        title: Roadmap
        short_description: What is next
      plain:
        number: 8
        title: Plain
    YAML
  }
}

run "plan_with_the_new_title" {
  command = plan

  # Every object's ID is 1, in each run of the stage (as setting-turned-off.tftest.hcl says).
  override_resource {
    target = module.labels.github_label.this
    values = { id = "1" }
  }
  override_resource {
    target = module.repos.github_repository_settings.this
    values = { id = "1" }
  }
  override_resource {
    target = module.planning.github_project.this
    values = { id = "1" }
  }

  assert {
    condition     = module.planning.projects["board"].title == "Roadmap"
    error_message = "the plan does not read board's new title"
  }
}
