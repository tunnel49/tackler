# unit — one unit's projects in the unit's folder, linked to billing. A project ID can't change
# and is unique across all of Google, so it is opaque (t49-<random>); the display name
# t49-<unit>-<name> and the labels say what it is for, and can change. Renaming a project here
# means a `moved` block for its address (the config key is only Tackler's handle).

variable "unit" {
  type = string
}

variable "folder_id" {
  description = "The unit's folder ID, made by root 1."
  type        = string
}

variable "billing_account" {
  type = string
}

variable "projects" {
  description = "name → { apis, integrity_tier, data_class } (docs/design.md, Classes)."
  type = map(object({
    apis           = optional(list(string), [])
    integrity_tier = string
    data_class     = string
  }))
  validation {
    # Display names: 4 to 30 characters.
    condition     = alltrue([for p, _ in var.projects : length("t49-${var.unit}-${p}") <= 30 && can(regex("^[a-z][a-z0-9-]*$", p))])
    error_message = "Project names: lowercase letters, digits and dashes, and t49-<unit>-<name> at most 30 characters."
  }
  validation {
    condition = alltrue([for p in values(var.projects) : contains(["control", "product", "sandbox"], p.integrity_tier)
    && contains(["public", "internal", "confidential", "restricted"], p.data_class)])
    error_message = "Every project needs integrity_tier (control, product or sandbox) and data_class (public, internal, confidential or restricted)."
  }
}

resource "random_string" "project" {
  for_each = var.projects
  length   = 6
  upper    = false
  special  = false
}

resource "google_project" "this" {
  for_each   = var.projects
  project_id = "t49-${random_string.project[each.key].result}"
  name       = "t49-${var.unit}-${each.key}"
  labels = {
    tackler-unit   = var.unit
    tackler-role   = each.key
    integrity-tier = each.value.integrity_tier
    data-class     = each.value.data_class
  }
  folder_id       = var.folder_id
  billing_account = var.billing_account
  deletion_policy = "PREVENT"
}

resource "google_project_service" "this" {
  for_each = merge([
    for p, cfg in var.projects : { for a in cfg.apis : "${p} ${a}" => { project = p, api = a } }
  ]...)
  project            = google_project.this[each.value.project].project_id
  service            = each.value.api
  disable_on_destroy = false
}
