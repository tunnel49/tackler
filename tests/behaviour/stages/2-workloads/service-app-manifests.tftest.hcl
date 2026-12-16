# Scenario: The service is given the other Apps' manifests
# (openspec/changes/setup-creates-every-app/specs/signin-service/spec.md.)

mock_provider "github" {
  alias = "labels"
}

mock_provider "github" {
  alias = "repos"
}

mock_provider "google" {}

# The stage 2 test inputs (openspec/changes/signin-deploy/specs/signin-service/spec.md): owner
# tunnel49, the placeholder token none for every module, state bucket example-state, billing
# account 0A0A0A-1B1B1B-2C2C2C, seed project t49-seedaa (number 123456789012) and the image
# digest sha256: followed by 64 a.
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


run "the_service_is_given_the_other_apps_manifests" {
  command = plan

  assert {
    condition = try(jsondecode(one([for e in google_cloud_run_v2_service.tackler.template[0].containers[0].env : e.value if e.name == "APP_MANIFESTS"])) == [
      for role in ["labels", "planning", "readonly", "repos"] : jsondecode(file("${path.module}/../../config/github/apps/${role}.json"))
    ], false)
    error_message = "the service's container is not given APP_MANIFESTS as a JSON array equal to the labels, planning, readonly and repos manifests, in that order"
  }
}
