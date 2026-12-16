# Scenario: A new project gets a random ID
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects (test-projects.project-factory/). The random part comes from the real
# hashicorp/random (it reads nothing live); Google and GitHub are stand-ins. Run 1 applies; run 2
# plans on its state and reads the IDs there: OpenTofu 1.13's `tofu test` gives an apply run's
# assertions the outputs of a module inside a module (each project's module in its unit's) as
# still unknown.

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

run "apply_with_the_test_projects" {
  command = apply
}

run "a_new_project_gets_a_random_id" {
  command = plan

  assert {
    condition = alltrue([
      for id in [module.unit["weave"].projects["example"].project_id, module.unit["lab"].projects["trial"].project_id] :
      can(regex("^t49-[a-z0-9]{6}$", id))
    ])
    error_message = "a project's ID doesn't match ^t49-[a-z0-9]{6}$: ${module.unit["weave"].projects["example"].project_id}, ${module.unit["lab"].projects["trial"].project_id}"
  }
  assert {
    condition     = module.unit["weave"].projects["example"].project_id != module.unit["lab"].projects["trial"].project_id
    error_message = "the two projects have the same ID"
  }
}
