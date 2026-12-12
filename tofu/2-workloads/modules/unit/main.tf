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
    condition     = alltrue([for p in values(var.projects) : contains(["control", "product", "sandbox"], p.integrity_tier)])
    error_message = "unit ${var.unit}: projects ${join(", ", [for name, p in var.projects : name if !contains(["control", "product", "sandbox"], p.integrity_tier)])} have an integrity tier that is not control, product or sandbox."
  }

  validation {
    condition     = alltrue([for p in values(var.projects) : contains(["public", "internal", "confidential", "restricted"], p.data_class)])
    error_message = "unit ${var.unit}: projects ${join(", ", [for name, p in var.projects : name if !contains(["public", "internal", "confidential", "restricted"], p.data_class)])} have a data class that is not public, internal, confidential or restricted."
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
}

output "projects" {
  description = "The unit's projects, by name."
  value       = google_project.this
}
