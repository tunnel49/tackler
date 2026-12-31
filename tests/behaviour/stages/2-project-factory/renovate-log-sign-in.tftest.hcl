# Scenario: Renovate's log job signs in from weave's main only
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

run "renovates_log_job_signs_in_from_weaves_main_only" {
  command = apply

  assert {
    condition     = toset(flatten([for u in module.unit : keys(u.providers)])) == toset(["loom/github/loom", "loom/github/weave"])
    error_message = "t49-weave-loom doesn't get exactly the providers loom and weave"
  }
  assert {
    condition     = module.unit["weave"].providers["loom/github/weave"].attribute_condition == "assertion.repository == 'tunnel49/weave' && assertion.repository_id == '1508440092' && assertion.repository_owner_id == '4225280' && assertion.ref == 'refs/heads/main' && assertion.environment == 'renovate-log'"
    error_message = "the provider weave doesn't admit only tunnel49/weave (IDs 1508440092, 4225280) on refs/heads/main in the environment renovate-log"
  }
  assert {
    condition = [
      for g in flatten([for u in module.unit : concat(
        [for k in values(u.key_grants) : "${k.crypto_key_id} ${k.role} ${k.member}"],
        [for s in values(u.secret_grants) : "${s.secret_id} ${s.role} ${s.member}"],
      )]) : g if strcontains(g, "tunnel49/weave")
    ] == ["${module.unit["weave"].secrets["loom/renovate-grafana-key"].id} roles/secretmanager.secretAccessor principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/tunnel49/weave:renovate-log"]
    error_message = "tunnel49/weave gets another right than reading renovate-grafana-key"
  }
}
