# project: one project of a unit: its random ID, the project in the unit's folder, linked to
# billing, and its APIs. One module per project entry, so that a rename moves all of it with
# one moved block (tofu/2-project-factory/maintenance.tf).

variable "unit" {
  type = string
}

variable "name" {
  description = "The project's name in config/gcp/project-factory/."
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

variable "kms" {
  description = "FAST's kms: keyrings: ring → { location, keys: key → {} }."
  type = object({
    keyrings = optional(map(object({
      location = string
      keys     = optional(map(object({})), {})
    })), {})
  })
  default = {}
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
    "tackler-stage"  = "2-project-factory"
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

# Each listed key ring and key, named t49-<6 random> (opaque, kept: docs/fast.md); what a key is
# for is its label tackler-role, <ring>-<key>.
locals {
  keys = merge([
    for ring, r in var.kms.keyrings : { for key, k in r.keys : "${ring}/${key}" => { ring = ring, key = key } }
  ]...)
}

resource "random_string" "key_ring" {
  for_each = var.kms.keyrings
  length   = 6
  lower    = true
  numeric  = true
  upper    = false
  special  = false
}

resource "google_kms_key_ring" "this" {
  for_each   = var.kms.keyrings
  project    = google_project.this.project_id
  name       = "t49-${random_string.key_ring[each.key].result}"
  location   = each.value.location
  depends_on = [google_project_service.this]

  lifecycle {
    prevent_destroy = true
  }
}

resource "random_string" "key" {
  for_each = local.keys
  length   = 6
  lower    = true
  numeric  = true
  upper    = false
  special  = false
}

resource "google_kms_crypto_key" "this" {
  for_each = local.keys
  name     = "t49-${random_string.key[each.key].result}"
  key_ring = google_kms_key_ring.this[each.value.ring].id
  purpose  = "ENCRYPT_DECRYPT"

  version_template {
    algorithm = "GOOGLE_SYMMETRIC_ENCRYPTION"
  }

  labels = {
    "managed-by"    = "tackler"
    "tackler-stage" = "2-project-factory"
    "tackler-role"  = "${each.value.ring}-${each.value.key}"
  }

  lifecycle {
    prevent_destroy = true
  }
}

output "key_rings" {
  description = "The project's key rings, by their name in its configuration."
  value       = google_kms_key_ring.this
}

output "keys" {
  description = "The project's keys, by <ring>/<key> in its configuration."
  value       = google_kms_crypto_key.this
}

output "project" {
  description = "The project."
  value       = google_project.this
}
