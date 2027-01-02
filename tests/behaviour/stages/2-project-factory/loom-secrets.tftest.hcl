# Scenario: Each of Loom's secrets, for its one environment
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

run "each_of_looms_secrets_for_its_one_environment" {
  command = apply

  assert {
    condition = {
      for name, s in module.unit["weave"].secrets : name => [for r in s.replication[0].user_managed[0].replicas : r.location]
      } == {
      "loom/temporal-api-key"     = ["europe-north1"]
      "loom/claude-token"         = ["europe-north1"]
      "loom/grafana-write-key"    = ["europe-north1"]
      "loom/renovate-grafana-key" = ["europe-north1"]
    }
    error_message = "t49-weave-loom doesn't get exactly the secrets temporal-api-key, claude-token, grafana-write-key and renovate-grafana-key, each kept in europe-north1 only"
  }
  assert {
    condition = sort([for g in values(module.unit["weave"].secret_grants) : "${g.secret_id} ${g.role} ${g.member}"]) == sort(flatten([
      for name, env in { "temporal-api-key" = "loom:build", "claude-token" = "loom:act", "grafana-write-key" = "loom:build", "renovate-grafana-key" = "weave:renovate-log" } : [
        "${module.unit["weave"].secrets["loom/${name}"].id} roles/secretmanager.secretAccessor principalSet://iam.googleapis.com/projects/123456789012/locations/global/workloadIdentityPools/github/attribute.repo_env/tunnel49/${env}",
        "${module.unit["weave"].secrets["loom/${name}"].id} roles/secretmanager.viewer group:gcp-organization-admins@tunnel49.net",
        "${module.unit["weave"].secrets["loom/${name}"].id} roles/secretmanager.secretVersionAdder group:gcp-organization-admins@tunnel49.net",
      ]
    ]))
    error_message = "the secrets aren't granted exactly reading to their one environment, and seeing and adding versions to the organization's admin group"
  }
}
