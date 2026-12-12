locals {
  # The units (config/gcp/units.yaml): read from the repository, not from Google Cloud.
  units = yamldecode(file("${path.module}/../../config/gcp/units.yaml"))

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
}
