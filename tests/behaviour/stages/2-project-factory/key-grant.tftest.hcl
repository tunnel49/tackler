# Scenario: A key granted to a GitHub environment
# (openspec/specs/unit-projects/spec.md.)
# Runs with keys.project-factory/: weave's example lists pool github and key vault/files with
# roles/cloudkms.cryptoKeyEncrypterDecrypter for $github_environment:github/acme/demo:build. The
# stand-in project's number is 123456789012.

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

run "a_key_granted_to_a_github_environment" {
  command = apply

  assert {
    condition = [for g in flatten([for u in module.unit : values(u.key_grants)]) : "${g.crypto_key_id} ${g.role} ${g.member}"] == [
      "${module.unit["weave"].keys["example/vault/files"].id} roles/cloudkms.cryptoKeyEncrypterDecrypter principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/acme/demo:build",
    ]
    error_message = "the stage doesn't grant exactly roles/cloudkms.cryptoKeyEncrypterDecrypter on key files to acme/demo's environment build in pool github"
  }
}
