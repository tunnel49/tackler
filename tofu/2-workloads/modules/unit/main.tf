# unit: one unit's projects, in the unit's folder, linked to billing.

variable "unit" {
  type = string
}

variable "folder_id" {
  description = "The unit's folder ID, as stage 1 hands it on."
  type        = string
}

variable "billing_account" {
  type = string
}

variable "projects" {
  description = "name → { apis, integrity_tier, data_class }, from config/gcp/units.yaml."
  type = map(object({
    apis           = optional(list(string), [])
    integrity_tier = string
    data_class     = string
  }))

  validation {
    condition     = alltrue([for name in keys(var.projects) : can(regex("^[a-z][a-z0-9-]*$", name))])
    error_message = "unit ${var.unit}, projects ${join(", ", [for name in keys(var.projects) : name if !can(regex("^[a-z][a-z0-9-]*$", name))])}: a name is lowercase letters, digits and dashes, starting with a letter."
  }

  # Main's classes (locals.allowed).
  validation {
    condition     = alltrue([for p in values(var.projects) : contains(local.allowed.integrity_tier, p.integrity_tier)])
    error_message = "unit ${var.unit}, projects ${join(", ", [for name, p in var.projects : name if !contains(local.allowed.integrity_tier, p.integrity_tier)])}: the integrity tier is not one of ${join(", ", local.allowed.integrity_tier)}."
  }

  validation {
    condition     = alltrue([for p in values(var.projects) : contains(local.allowed.data_class, p.data_class)])
    error_message = "unit ${var.unit}, projects ${join(", ", [for name, p in var.projects : name if !contains(local.allowed.data_class, p.data_class)])}: the data class is not one of ${join(", ", local.allowed.data_class)}."
  }
}

locals {
  # The classes a project may have, as main allows them.
  allowed = {
    integrity_tier = ["control", "product", "sandbox"]
    data_class     = ["public", "internal", "confidential", "restricted"]
  }
}

# The random part of each project's ID: made at the first apply, kept in state for the
# project's life.
resource "random_string" "id" {
  for_each = var.projects
  length   = 6
  lower    = true
  numeric  = true
  upper    = false
  special  = false
}

resource "google_project" "this" {
  for_each        = var.projects
  project_id      = "t49-${random_string.id[each.key].result}"
  name            = "t49-${var.unit}-${each.key}"
  folder_id       = var.folder_id
  billing_account = var.billing_account

  labels = {
    "managed-by"     = "tackler"
    "tackler-stage"  = "2-workloads"
    "tackler-unit"   = var.unit
    "tackler-role"   = each.key
    "integrity-tier" = each.value.integrity_tier
    "data-class"     = each.value.data_class
  }

  # A plan that would destroy or replace a project fails, naming it.
  lifecycle {
    prevent_destroy = true
  }
}

# Each listed API of each project, one object per API, keyed "<project> <API>".
resource "google_project_service" "this" {
  for_each = merge([
    for name, p in var.projects : { for api in p.apis : "${name} ${api}" => { project = name, api = api } }
  ]...)
  project = google_project.this[each.value.project].project_id
  service = each.value.api

  # An API taken out of the configuration, or destroyed with its object, stays on, and so do
  # the APIs that depend on it.
  disable_on_destroy         = false
  disable_dependent_services = false
}

output "projects" {
  description = "The unit's projects, by name."
  value       = google_project.this
}
