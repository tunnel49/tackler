# Scenario: The four roles on each unit folder
# (openspec/changes/stage-1-unit-folders/specs/unit-folders/spec.md.)
# Runs with units weave and lab (weave-and-lab.units.yaml). The grants are read by address:
# google_folder_iam_member.unit, one member at a time.

mock_provider "google" {}

# The test inputs: seed project example-seed (stage 1 names tackler-workloads-rw from it, as
# stage 0 names its service accounts) and state bucket example-state.
variables {
  seed_project = "example-seed"
  state_bucket = "example-state"
}

# The stand-in outputs/0-bootstrap.json, handing on the units folder 111111111111.
override_data {
  target = data.google_storage_bucket_object_content.handed_on
  values = { content = "{\"units_folder\":\"111111111111\"}" }
}

# Stand-in values: under mock_provider a folder's name is random, so the unit folders get the
# names the provider returns, and a grant on one is planned on that name.
override_resource {
  target = google_folder.unit["weave"]
  values = { name = "folders/222222222222" }
}
override_resource {
  target = google_folder.unit["lab"]
  values = { name = "folders/333333333333" }
}

run "the_four_roles_on_each_unit_folder" {
  command = plan

  assert {
    condition = toset([for g in google_folder_iam_member.unit : { on = trimprefix(g.folder, "folders/"), role = g.role, member = g.member }]) == toset(flatten([
      for folder in ["222222222222", "333333333333"] : [
        for role in [
          "roles/resourcemanager.projectCreator",
          "roles/resourcemanager.projectIamAdmin",
          "roles/serviceusage.serviceUsageAdmin",
          "roles/resourcemanager.folderViewer",
        ] : { on = folder, role = role, member = "serviceAccount:tackler-workloads-rw@example-seed.iam.gserviceaccount.com" }
      ]
    ]))
    error_message = "the planned grants on the unit folders weave (folders/222222222222) and lab (folders/333333333333) are not exactly projectCreator, projectIamAdmin, serviceUsageAdmin and folderViewer for tackler-workloads-rw@example-seed.iam.gserviceaccount.com on each"
  }
  assert {
    condition     = length(google_folder_iam_member.unit) == 8
    error_message = "stage 1 does not plan exactly eight grants (four roles on each of two unit folders), one member at a time"
  }
}
