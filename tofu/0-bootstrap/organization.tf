# The organization's objects stage 0 makes (docs/design.md, Stage 0): folder units, which holds
# the units stage 1 makes. Its configured roles are granted in access.tf, by reference.
resource "google_folder" "units" {
  display_name = "units"
  parent       = "organizations/${var.org_id}"
}

# The organization baseline (spec organization-baseline): folder foundation holds what every
# unit shares, such as the logs project.
resource "google_folder" "foundation" {
  display_name = "foundation"
  parent       = "organizations/${var.org_id}"
  lifecycle {
    prevent_destroy = true
  }
}

# What stage 0 hands on to stage 1: the units folder's ID, in the state bucket.
resource "google_storage_bucket_object" "handed_on" {
  bucket       = google_storage_bucket.state.name
  name         = "outputs/0-bootstrap.json"
  content_type = "application/json"
  content      = jsonencode({ units_folder = google_folder.units.folder_id })
}
