# Scenario: Main's units list Loom's project only
# (openspec/specs/unit-projects/spec.md.)
# Runs with the repository's config/gcp/project-factory/.

mock_provider "google" {}

# The test inputs: state bucket example-state, billing account 0A0A0A-1B1B1B-2C2C2C.
variables {
  state_bucket    = "example-state"
  billing_account = "0A0A0A-1B1B1B-2C2C2C"
}

# The stand-in outputs/0-bootstrap.json, handing on the unit folders 222222222222 (weave) and
# 333333333333 (lab).
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units\":{\"weave\":\"222222222222\",\"lab\":\"333333333333\"}}" }
}

run "mains_units_list_looms_project_only" {
  command = plan

  assert {
    condition     = [for p in flatten([for u in module.unit : values(u.projects)]) : "${p.name} in ${p.folder_id}"] == ["t49-weave-loom in 222222222222"]
    error_message = "the stage does not plan exactly one project, t49-weave-loom in folder 222222222222"
  }
}
