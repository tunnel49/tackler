# Scenario: Weave has loom's labels for ideas, outdated issues, the focus and waiting designs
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

run "weave_has_looms_labels" {
  command = plan

  assert {
    condition = {
      for l in module.labels.labels : l.name => [l.color, l.description] if l.repository == "weave"
      } == {
      idea           = ["d876e3", "Capture kind Idea, as a label so REST search finds it"]
      outdated       = ["bfbfbf", "No longer matches what was decided; kept as history"]
      "⭐focus"       = ["fbca04", "Key to the current focus, so it comes first"]
      needs-approval = ["d4c5f9", "Its design waits for a person's approval"]
    }
    error_message = "stage 2 does not plan exactly the labels idea, outdated, ⭐focus and needs-approval in weave, with loom's colours and descriptions"
  }
}
