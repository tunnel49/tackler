# Scenario: A display name of 30 characters is accepted
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects plus a project in weave whose display name is exactly 30
# characters long (thirty-characters.project-factory/): the plan succeeds and plans that project.

mock_provider "github" {
  alias = "labels"
}

mock_provider "github" {
  alias = "repos"
}

mock_provider "google" {}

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

# The stand-in outputs/1-resman.json, handing on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
}

run "plan_with_a_display_name_of_30_characters" {
  command = plan

  assert {
    condition     = module.unit["weave"].projects["twenty-characters-ok"].name == "t49-weave-twenty-characters-ok"
    error_message = "the plan does not plan t49-weave-twenty-characters-ok"
  }
}
