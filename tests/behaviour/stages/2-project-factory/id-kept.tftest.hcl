# Scenario: The ID is kept
# (openspec/specs/unit-projects/spec.md.)
# Run 1 applies the stage with the test projects (test-projects.project-factory/). The stage reads its
# projects from config/gcp/project-factory/ with file(), not from an input, so run 2 applies the
# helper module set-units/, which writes the copy's config/gcp/project-factory/ with example's data class
# confidential. Run 3 plans the stage again on run 1's state: each project's ID must be known in
# the plan (an ID drawn again would be known only after apply) and still have the shape of a
# drawn ID. The Go test reads its plan (tofu test -verbose prints it): nothing added or
# destroyed, so no project or ID replaced. hashicorp/random is not stood in for: its IDs are
# drawn as they would be.

# Tackler's provider, stood in for, under the local name the stage gives the labels module.
# The test inputs: outputs bucket example-outputs, billing account 0A0A0A-1B1B1B-2C2C2C.
variables {
  outputs_bucket  = "example-outputs"
  billing_account = "0A0A0A-1B1B1B-2C2C2C"
}

# Google, stood in for: in each run of the stage (not the helper module's, which reads nothing),
# the stand-in tfvars/0-org-setup.auto.tfvars.json hands on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
mock_provider "google" {}

run "apply_with_the_test_projects" {
  command = apply

  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
  }
}

run "make_example_confidential" {
  command = apply

  module {
    source = "./tests/set-units"
  }

  variables {
    files = {
      "folders/weave/.config.yaml" = ""
      "folders/weave/example.yaml" = <<-YAML
        services:
        - run.googleapis.com
        - storage.googleapis.com
        integrity_tier: product
        data_class: confidential
      YAML
      "folders/lab/.config.yaml"   = ""
      "folders/lab/trial.yaml"     = <<-YAML
        integrity_tier: sandbox
        data_class: public
      YAML
    }
  }
}

run "plan_with_example_confidential" {
  command = plan

  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
  }

  assert {
    condition = length(flatten([for u in module.unit : values(u.projects)])) == 2 && alltrue(flatten([
      for u in module.unit : [for p in values(u.projects) : can(regex("^t49-[a-z0-9]{6}$", p.project_id))]
    ]))
    error_message = "a project's ID is not kept: the plan gives it no ID of the shape t49-<6 lowercase letters or digits>"
  }
}
