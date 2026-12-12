# Scenario: Main's smoke label stays
# (openspec/specs/github-labels/spec.md.)
# Runs with the repository's config/github/labels.yaml.

# Tackler's provider, stood in for, under the local name the stage gives the labels module.
mock_provider "github" {
  alias = "labels"
}

# The stand-in Gandi provider, under the configuration the dns module gets.
mock_provider "gandi" {
  alias = "dns"
}

# The test inputs: owner tunnel49, the placeholder token none for every module and for Gandi,
# state bucket example-state and billing account 0A0A0A-1B1B1B-2C2C2C.
variables {
  owner           = "tunnel49"
  token_labels    = "none"
  token_gandi     = "none"
  state_bucket    = "example-state"
  billing_account = "0A0A0A-1B1B1B-2C2C2C"
}

# Google, stood in for: the stand-in outputs/1-resman.json hands on the unit weave.
mock_provider "google" {}

override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\"}}" }
}

run "mains_smoke_label_stays" {
  command = plan

  assert {
    condition     = length(module.labels.labels) == 1
    error_message = "stage 2 does not plan exactly one label with the repository's config/github/labels.yaml"
  }
  assert {
    condition = anytrue([
      for l in module.labels.labels :
      l.repository == "tackler" && l.name == "tackler:smoke" && l.color == "c5def5" && l.description == "Created by tackler's first apply; safe to delete"
    ])
    error_message = "tackler:smoke is not planned in tackler with colour c5def5 and description \"Created by tackler's first apply; safe to delete\""
  }
}
