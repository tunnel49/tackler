# Scenario: A secret granted to a GitHub environment and a group
# (openspec/specs/unit-projects/spec.md.)
# Runs with secrets.project-factory/: weave's example lists pool github and secret api-key with
# roles/secretmanager.secretAccessor for $github_environment:github/acme/demo:build and
# roles/secretmanager.secretVersionAdder for group:admins@example.com. The stand-in project's
# number is 123456789012.

mock_provider "google" {
  mock_resource "google_project" {
    defaults = { number = "123456789012" }
  }
}

# The test inputs: outputs bucket example-outputs, billing account 0A0A0A-1B1B1B-2C2C2C.
variables {
  outputs_bucket  = "example-outputs"
  billing_account = "0A0A0A-1B1B1B-2C2C2C"
}

# The stand-in tfvars/0-org-setup.auto.tfvars.json, handing on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
}

run "a_secret_granted_to_a_github_environment_and_a_group" {
  command = apply

  assert {
    condition = sort([for g in flatten([for u in module.unit : values(u.secret_grants)]) : "${g.secret_id} ${g.role} ${g.member}"]) == sort([
      "${module.unit["weave"].secrets["example/api-key"].id} roles/secretmanager.secretAccessor principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/acme/demo:build",
      "${module.unit["weave"].secrets["example/api-key"].id} roles/secretmanager.secretVersionAdder group:admins@example.com",
    ])
    error_message = "secret api-key isn't granted exactly reading to acme/demo's environment build in pool github and adding versions to group:admins@example.com"
  }
}
