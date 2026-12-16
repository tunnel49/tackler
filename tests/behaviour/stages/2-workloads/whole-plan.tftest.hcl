# The planning scenario of this stage for ci's plan comparison (spec plan-compare, Requirement
# "ci compares each stage's plan with the merge base's"; change ci-plan-compare): ci plans the
# stage with this file at a pull request's merge base and at its head, and compares the planned
# objects. Stand-in providers and the test inputs: no call to Google Cloud or GitHub. Kept to
# what any version of the stage needs, so it fits the merge base too.

mock_provider "github" {
  alias = "labels"
}

mock_provider "github" {
  alias = "repos"
}

mock_provider "google" {}

# The test inputs, but the seed project number: the repository's, which
# config/github/apps/signin.json's callback names (the plan fails unless it is the sign-in
# service's own address; design.md of ci-plan-compare, Decision 6).
variables {
  owner               = "tunnel49"
  token_labels        = "none"
  token_repos         = "none"
  state_bucket        = "example-state"
  billing_account     = "0A0A0A-1B1B1B-2C2C2C"
  seed_project        = "t49-seedaa"
  seed_project_number = "737222645890"
  kms_key_ring        = "projects/t49-seedaa/locations/europe-north1/keyRings/t49-ringaa"
  signin_image        = "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
}

# The stand-in outputs/1-resman.json, handing on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
}

run "whole" {
  command = plan
}
