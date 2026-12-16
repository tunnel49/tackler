# project: one project of a unit: its random ID, the project in the unit's folder, linked to
# billing, and its APIs. One module per project entry, so that a rename moves all of it with
# one moved block (tofu/2-workloads/maintenance.tf).

variable "unit" {
  type = string
}

variable "name" {
  description = "The project's name: its file's in config/gcp/project-factory/projects/<unit>/."
  type        = string
}

variable "folder_id" {
  description = "The unit's folder ID, as stage 1 hands it on."
  type        = string
}

variable "billing_account" {
  type = string
}

variable "apis" {
  type = list(string)
}

variable "integrity_tier" {
  type = string
}

variable "data_class" {
  type = string
}

# The random part of the project's ID: made at the first apply, kept in state for the
# project's life.
resource "random_string" "id" {
  length  = 6
  lower   = true
  numeric = true
  upper   = false
  special = false
}

resource "google_project" "this" {
  project_id      = "t49-${random_string.id.result}"
  name            = "t49-${var.unit}-${var.name}"
  folder_id       = var.folder_id
  billing_account = var.billing_account

  labels = {
    "managed-by"     = "tackler"
    "tackler-stage"  = "2-workloads"
    "tackler-unit"   = var.unit
    "tackler-role"   = var.name
    "integrity-tier" = var.integrity_tier
    "data-class"     = var.data_class
  }

  # A plan that would destroy or replace a project fails, naming it.
  lifecycle {
    prevent_destroy = true
  }
}

# Each listed API, one object per API.
resource "google_project_service" "this" {
  for_each = toset(var.apis)
  project  = google_project.this.project_id
  service  = each.value

  # An API taken out of the configuration, or destroyed with its object, stays on, and so do
  # the APIs that depend on it.
  disable_on_destroy         = false
  disable_dependent_services = false
}

output "project" {
  description = "The project."
  value       = google_project.this
}
