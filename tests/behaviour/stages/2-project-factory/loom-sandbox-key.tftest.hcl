# Scenario: The sandbox's key, for Loom's main environments only
# (openspec/specs/unit-projects/spec.md.)
# Runs with the repository's config/gcp/project-factory/ (weave's loom.yaml). The stand-in
# project's number is 123456789012.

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

run "the_sandboxs_key_for_looms_main_environments_only" {
  command = apply

  assert {
    condition = (
      length(flatten([for u in module.unit : values(u.keys)])) == 1
      && module.unit["weave"].keys["loom/sandbox/artifacts"].labels["tackler-role"] == "sandbox-artifacts"
    )
    error_message = "t49-weave-loom doesn't get exactly one key, labelled tackler-role=sandbox-artifacts"
  }
  assert {
    condition = toset([for g in flatten([for u in module.unit : values(u.key_grants)]) : "${g.crypto_key_id} ${g.role} ${g.member}"]) == toset([
      for env in ["prepare", "act", "finalize"] :
      "${module.unit["weave"].keys["loom/sandbox/artifacts"].id} roles/cloudkms.cryptoKeyEncrypterDecrypter principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/tunnel49/loom:${env}"
    ]) && length(flatten([for u in module.unit : values(u.key_grants)])) == 3
    error_message = "the sandbox's key isn't granted exactly encrypt/decrypt to tunnel49/loom's environments prepare, act and finalize"
  }
  assert {
    condition = [for p in flatten([for u in module.unit : values(u.providers)]) : startswith(p.attribute_condition,
      "assertion.repository == 'tunnel49/loom' && assertion.repository_id == '1489577150' && assertion.repository_owner_id == '4225280' && assertion.ref == 'refs/heads/main' && "
    )] == [true]
    error_message = "the one provider doesn't admit only tunnel49/loom (IDs 1489577150, 4225280) on refs/heads/main"
  }
}
