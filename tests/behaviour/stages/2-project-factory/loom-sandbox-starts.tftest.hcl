# Scenario: The sandbox's jobs, by who started the run
# (openspec/specs/unit-projects/spec.md.)
# Runs with the repository's config/gcp/project-factory/ (weave's loom.yaml). The stand-in
# project's number is 123456789012. The condition is a CEL expression, which OpenTofu can't evaluate:
# the test compares its whole text.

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

run "the_sandboxs_jobs_by_who_started_the_run" {
  command = apply

  assert {
    condition = [for p in flatten([for u in module.unit : values(u.providers)]) : p.attribute_condition] == [join(" && ", [
      "assertion.repository == 'tunnel49/loom' && assertion.repository_id == '1489577150' && assertion.repository_owner_id == '4225280' && assertion.ref == 'refs/heads/main'",
      "(!(assertion.environment in ['prepare', 'act', 'finalize']) || assertion.event_name == 'push' || (assertion.event_name == 'workflow_dispatch' && assertion.actor_id == '41898282' && assertion.run_attempt == '1'))",
    ])]
    error_message = "the one provider doesn't admit the sandbox's environments only from a push, or from the first attempt of a run that a workflow started with its own token"
  }
}
