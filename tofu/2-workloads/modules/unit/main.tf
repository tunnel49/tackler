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
}

resource "google_project" "this" {
  for_each        = var.projects
  project_id      = "t49-${var.unit}-${each.key}"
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
