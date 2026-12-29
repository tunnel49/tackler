# Scenario: Main's smoke label stays
# (openspec/specs/github-labels/spec.md.)
# Runs with the repository's config/github/labels.yaml.

# Tackler's provider, stood in for, under the local name the stage gives the labels module.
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

run "mains_smoke_label_stays" {
  command = plan

  assert {
    condition     = length([for l in module.labels.labels : l if l.repository == "tackler"]) == 4
    error_message = "stage 2 does not plan exactly four labels in tackler with the repository's config/github/labels.yaml"
  }
  assert {
    condition = anytrue([
      for l in module.labels.labels :
      l.repository == "tackler" && l.name == "tackler:smoke" && l.color == "c5def5" && l.description == "Created by tackler's first apply; safe to delete"
    ])
    error_message = "tackler:smoke is not planned in tackler with colour c5def5 and description \"Created by tackler's first apply; safe to delete\""
  }
  assert {
    condition = anytrue([
      for l in module.labels.labels :
      l.repository == "tackler" && l.name == "tackler:manual" && l.color == "d93f0b" && l.description == "Steps only the owner can take, kept by Setup · Plan"
    ])
    error_message = "tackler:manual is not planned in tackler with colour d93f0b and its description"
  }
  assert {
    condition = anytrue([
      for l in module.labels.labels :
      l.repository == "tackler" && l.name == "⭐focus" && l.color == "fbca04" && l.description == "Key to the current focus, so it comes first"
    ])
    error_message = "⭐focus is not planned in tackler with colour fbca04 and its description"
  }
  assert {
    condition = anytrue([
      for l in module.labels.labels :
      l.repository == "tackler" && l.name == "needs-approval" && l.color == "d4c5f9" && l.description == "Its design waits for a person's approval"
    ])
    error_message = "needs-approval is not planned in tackler with colour d4c5f9 and its description"
  }
}
