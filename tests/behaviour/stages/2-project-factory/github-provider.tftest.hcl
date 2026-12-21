# Scenario: A GitHub provider as configured
# (openspec/specs/unit-projects/spec.md.)
# Runs with keys.project-factory/: weave's example lists pool github with provider demo
# (template github, its condition and its mapping of attribute.repo_env). Applied with stand-in
# providers, then planned again, so the project's ID is known.

mock_provider "google" {}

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

run "apply_with_the_provider" {
  command = apply
}

run "a_github_provider_as_configured" {
  command = plan

  assert {
    condition = (
      length(flatten([for u in module.unit : values(u.pools)])) == 1
      && module.unit["weave"].pools["example/github"].workload_identity_pool_id == "github"
      && module.unit["weave"].pools["example/github"].project == module.unit["weave"].projects["example"].project_id
    )
    error_message = "the stage does not make exactly one pool, github, in t49-weave-example's project"
  }
  assert {
    condition = (
      length(flatten([for u in module.unit : values(u.providers)])) == 1
      && module.unit["weave"].providers["example/github/demo"].workload_identity_pool_id == "github"
      && module.unit["weave"].providers["example/github/demo"].workload_identity_pool_provider_id == "demo"
      && module.unit["weave"].providers["example/github/demo"].oidc[0].issuer_uri == "https://token.actions.githubusercontent.com"
    )
    error_message = "the stage does not make exactly one provider, demo in pool github, for GitHub Actions' tokens"
  }
  assert {
    condition     = module.unit["weave"].providers["example/github/demo"].attribute_condition == "assertion.repository == 'acme/demo' && assertion.ref == 'refs/heads/main'"
    error_message = "provider demo's condition isn't exactly the configured one: ${module.unit["weave"].providers["example/github/demo"].attribute_condition}"
  }
  assert {
    condition = (
      module.unit["weave"].providers["example/github/demo"].attribute_mapping["attribute.repo_env"] == "assertion.repository + ':' + assertion.environment"
      && module.unit["weave"].providers["example/github/demo"].attribute_mapping["google.subject"] == "assertion.sub"
    )
    error_message = "provider demo's mapping doesn't hold attribute.repo_env as configured and FAST's google.subject"
  }
}
