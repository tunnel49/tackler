# The organization's objects stage 0 makes (docs/design.md, Stage 0): folder units, which holds
# the units stage 1 makes. Its configured roles are granted in access.tf, by reference.
resource "google_folder" "units" {
  display_name = "units"
  parent       = "organizations/${var.org_id}"
}
