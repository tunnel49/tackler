# Scenario: Each configured label is planned
# (openspec/specs/github-labels/spec.md.)
# Runs with the test labels (tackler-and-loom.labels.yaml).

# The stand-in for Tackler's provider, under the local name the labels module gets it from.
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

run "each_configured_label_is_planned" {
  command = plan

  assert {
    condition     = toset(keys(module.labels.labels)) == toset(["tackler/tackler:smoke", "tackler/tackler:other", "loom/loom:test"])
    error_message = "stage 2 does not plan exactly the three test labels (tackler:smoke and tackler:other in tackler, loom:test in loom)"
  }
  assert {
    condition = (
      module.labels.labels["tackler/tackler:smoke"].repository == "tackler" &&
      module.labels.labels["tackler/tackler:smoke"].name == "tackler:smoke" &&
      module.labels.labels["tackler/tackler:smoke"].color == "0e8a16" &&
      module.labels.labels["tackler/tackler:smoke"].description == "Proves the path"
    )
    error_message = "tackler:smoke is not planned in tackler with colour 0e8a16 and description \"Proves the path\""
  }
  assert {
    condition = (
      module.labels.labels["tackler/tackler:other"].repository == "tackler" &&
      module.labels.labels["tackler/tackler:other"].name == "tackler:other" &&
      module.labels.labels["tackler/tackler:other"].color == "1d76db"
    )
    error_message = "tackler:other is not planned in tackler with colour 1d76db"
  }
  assert {
    condition = (
      module.labels.labels["loom/loom:test"].repository == "loom" &&
      module.labels.labels["loom/loom:test"].name == "loom:test" &&
      module.labels.labels["loom/loom:test"].color == "fbca04" &&
      module.labels.labels["loom/loom:test"].description == "A test label"
    )
    error_message = "loom:test is not planned in loom with colour fbca04 and description \"A test label\""
  }
  # Each planned label sets only its repository, name, colour and description: nothing else
  # (no mark of Tackler) besides the ID the provider computes.
  assert {
    condition     = alltrue([for l in module.labels.labels : toset(keys(l)) == toset(["id", "repository", "name", "color", "description"])])
    error_message = "a planned label sets something other than its repository, name, colour and description"
  }
}
