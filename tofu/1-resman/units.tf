locals {
  # The units, in FAST's project-factory dataset (config/gcp/project-factory/, FAST v61.0.0):
  # each folders/<unit>/.config.yaml is a unit. Read from the repository, not from Google Cloud.
  units = {
    for c in fileset("${path.module}/../../config/gcp/project-factory", "folders/*/.config.yaml") : split("/", c)[1] => {}
  }

  # The units folder's ID, as stage 0 hands it on.
  units_folder = jsondecode(data.google_storage_bucket_object_content.handed_on.content).units_folder
}

# What stage 0 hands on (tofu/0-bootstrap/organization.tf), read from the state bucket.
data "google_storage_bucket_object_content" "handed_on" {
  bucket = var.state_bucket
  name   = "outputs/0-bootstrap.json"
}

# One folder for each unit, directly inside the folder units.
resource "google_folder" "unit" {
  for_each     = local.units
  display_name = each.key
  parent       = "folders/${local.units_folder}"

  # A unit taken out of config/gcp/project-factory/ keeps its folder: a plan that would delete
  # one fails.
  lifecycle {
    prevent_destroy = true
  }
}

# The unit folders' IDs, handed on to stage 2 by the unit's name.
resource "google_storage_bucket_object" "outputs" {
  bucket       = var.state_bucket
  name         = "outputs/1-resman.json"
  content_type = "application/json"
  content      = jsonencode({ units = { for unit, folder in google_folder.unit : unit => folder.folder_id } })
}
