# unit — one unit's projects, t49-<unit>-<name>, in the unit's folder, linked to billing.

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
}

resource "google_project" "this" {
  for_each        = var.projects
  project_id      = "t49-${var.unit}-${each.key}"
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
