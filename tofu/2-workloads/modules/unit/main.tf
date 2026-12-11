# unit — one unit's projects in the unit's folder, linked to billing. The name is
# t49-<unit>-<name>; the ID adds a random 4-character suffix, because project IDs are unique
# across all of Google (and a deleted project's ID stays taken for 30 days).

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
  description = "name → { apis }."
  type = map(object({
    apis = optional(list(string), [])
  }))
  validation {
    # A project ID is at most 30 characters: t49-<unit>-<name>-<4 hex>.
    condition     = alltrue([for p, _ in var.projects : length("t49-${var.unit}-${p}") <= 25 && can(regex("^[a-z][a-z0-9-]*$", p))])
    error_message = "Project names: lowercase letters, digits and dashes, and t49-<unit>-<name> at most 25 characters."
  }
}

resource "random_id" "project" {
  for_each    = var.projects
  byte_length = 2
}

resource "google_project" "this" {
  for_each        = var.projects
  project_id      = "t49-${var.unit}-${each.key}-${random_id.project[each.key].hex}"
  name            = "t49-${var.unit}-${each.key}"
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
