# Scenario: A unit not yet handed on is named
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects (test-projects.project-factory/) but a stand-in outputs/1-resman.json that
# hands on weave only. In a plan a failed check block is a warning, but tofu test fails the run
# with it: the first run expects it (check.units_handed_on) and checks that the plan otherwise
# succeeds with t49-weave-example only; the second doesn't expect it, and the Go test reads its
# message, which names lab and says that stage 1 has not handed it on yet. (A failed run skips
# the runs after it, so the failing one comes last.)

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

# The stand-in outputs/1-resman.json, handing on the unit folder 222222222222 (weave) only.
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\"}}" }
}

run "plan_with_lab_not_handed_on" {
  command         = plan
  expect_failures = [check.units_handed_on]

  assert {
    condition = toset(flatten([for u in module.unit : [for p in values(u.projects) : p.name]])) == toset([
      "t49-weave-example",
    ]) && length(flatten([for u in module.unit : values(u.projects)])) == 1
    error_message = "stage 2 does not plan exactly t49-weave-example (and no project in lab)"
  }
}

run "warning_names_lab" {
  command = plan
}
