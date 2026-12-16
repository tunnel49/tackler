# Scenario: Each listed project is planned in its unit's folder
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects (test-projects.project-factory/).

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

run "each_listed_project_is_planned_in_its_units_folder" {
  command = plan

  assert {
    condition = toset(flatten([for u in module.unit : [for p in values(u.projects) : "${p.name} in ${p.folder_id}"]])) == toset([
      "t49-weave-example in 222222222222",
      "t49-lab-trial in 333333333333",
    ]) && length(flatten([for u in module.unit : values(u.projects)])) == 2
    error_message = "stage 2 does not plan exactly t49-weave-example in folder 222222222222 and t49-lab-trial in folder 333333333333"
  }
  assert {
    condition     = alltrue(flatten([for u in module.unit : [for p in values(u.projects) : p.billing_account == "0A0A0A-1B1B1B-2C2C2C"]]))
    error_message = "a planned project is not linked to billing account 0A0A0A-1B1B1B-2C2C2C"
  }
}
