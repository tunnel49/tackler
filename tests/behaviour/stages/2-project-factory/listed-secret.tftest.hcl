# Scenario: A listed secret is planned in its project
# (openspec/specs/unit-projects/spec.md.)
# Runs with the test projects plus a secret (secrets.project-factory/): weave's example lists secret
# api-key, kept in europe-north1. Applied with stand-in providers, then planned again, so the
# project's random ID is known.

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

run "apply_with_the_secret" {
  command = apply
}

run "a_listed_secret_is_planned_in_its_project" {
  command = plan

  assert {
    condition     = [for u in ["weave", "lab"] : keys(module.unit[u].secrets)] == [["example/api-key"], []]
    error_message = "the stage does not make exactly one secret, api-key in weave's example"
  }
  assert {
    condition = (
      module.unit["weave"].secrets["example/api-key"].project == module.unit["weave"].projects["example"].project_id
      && module.unit["weave"].secrets["example/api-key"].secret_id == "api-key"
    )
    error_message = "secret api-key is not named api-key in t49-weave-example's project"
  }
  assert {
    condition = (
      length(module.unit["weave"].secrets["example/api-key"].replication[0].auto) == 0
      && [for r in module.unit["weave"].secrets["example/api-key"].replication[0].user_managed[0].replicas : r.location] == ["europe-north1"]
    )
    error_message = "secret api-key is not kept in europe-north1 only"
  }
  assert {
    condition = module.unit["weave"].secrets["example/api-key"].labels == tomap({
      "managed-by"    = "tackler"
      "tackler-stage" = "2-project-factory"
      "tackler-role"  = "api-key"
    })
    error_message = "secret api-key doesn't carry exactly managed-by=tackler, tackler-stage=2-project-factory, tackler-role=api-key"
  }
}
