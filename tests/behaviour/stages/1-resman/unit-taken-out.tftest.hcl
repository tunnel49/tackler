# Scenario: A unit taken out of the configuration
# (openspec/specs/unit-folders/spec.md.)
# Run 1 applies stage 1 with units weave and lab (weave-and-lab.project-factory/). Stage 1 reads its
# units from config/gcp/project-factory/ with fileset(), not from an input, so run 2 applies the helper
# module take-lab-out/ (built-in terraform_data only), which writes the copy's config/gcp/project-factory/ with
# unit weave only. Run 3 plans stage 1 again on run 1's state: lab's folder would be destroyed,
# which the plan must refuse. The Go test checks that run 3 fails naming lab.

mock_provider "google" {}

# The test inputs: seed project example-seed and state bucket example-state.
variables {
  seed_project = "example-seed"
  state_bucket = "example-state"
}

run "apply_with_weave_and_lab" {
  command = apply

  # The stand-in outputs/0-bootstrap.json, handing on the units folder 111111111111 (in each
  # run of the stage, not the file: the helper module has no such data source).
  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units_folder\":\"111111111111\"}" }
  }

  assert {
    condition     = toset(keys(google_folder.unit)) == toset(["weave", "lab"])
    error_message = "run 1 did not apply unit folders weave and lab"
  }
}

run "take_lab_out" {
  command = apply

  module {
    source = "./tests/take-lab-out"
  }

  variables {
    files = {
      "folders/weave/.config.yaml" = ""
    }
  }
}

run "plan_with_weave_only" {
  command = plan

  # The stand-in outputs/0-bootstrap.json, handing on the units folder 111111111111 (in each
  # run of the stage, not the file: the helper module has no such data source).
  override_data {
    target = data.google_storage_bucket_object_content.handed_on
    values = { content = "{\"units_folder\":\"111111111111\"}" }
  }
}
