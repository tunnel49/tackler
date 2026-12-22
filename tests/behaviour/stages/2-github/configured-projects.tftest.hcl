# Scenario: Each configured project is planned
# (openspec/specs/github-projects/spec.md.)
# Runs with the test projects (board-and-plain.projects.yaml).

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

run "each_configured_project_is_planned" {
  command = plan

  assert {
    condition     = toset(keys(module.planning.projects)) == toset(["board", "plain"])
    error_message = "stage 2 does not plan exactly the projects board and plain"
  }
  assert {
    condition = (
      module.planning.projects["board"].number == 7 && module.planning.projects["board"].title == "Board" &&
      module.planning.projects["board"].short_description == "What is next"
    )
    error_message = "board is not planned as number 7, titled Board, with the short description What is next"
  }
  assert {
    condition = (
      module.planning.projects["plain"].number == 8 && module.planning.projects["plain"].title == "Plain" &&
      module.planning.projects["plain"].short_description == ""
    )
    error_message = "plain is not planned as number 8, titled Plain, with an empty short description"
  }
}
