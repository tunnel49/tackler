# planning: the organization's existing GitHub Projects, with the planning module's own
# credential. Keyed by Tackler's own name for the project, so a new title is an update. It never
# creates or deletes a project. Status options, fields and views are managed where the project lists them.
# The organization's issue types and issue fields are in issues.tf.

terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
  }
}

variable "projects" {
  description = "Tackler's name for a project to its number, title, short description, Status options, fields and views."
  type = map(object({
    number            = number
    title             = string
    short_description = optional(string, "")
    # null: the options are left as they are on GitHub.
    status_options = optional(list(object({
      name        = string
      color       = string
      description = optional(string, "")
    })))
    fields = optional(map(object({
      name = string
      options = list(object({
        name        = string
        color       = string
        description = optional(string, "")
      }))
    })), {})
    views = optional(map(object({
      name              = string
      layout            = string
      filter            = optional(string, "")
      group_by          = optional(string)
      vertical_group_by = optional(string)
      # null: the view keeps the fields it shows.
      visible_fields = optional(list(string))
    })), {})
  }))
}

locals {
  # Each field, keyed by Tackler's names: "<project>/<field>".
  fields = merge([
    for key, project in var.projects : {
      for name, field in project.fields : "${key}/${name}" => merge(field, { project = project.number })
    }
  ]...)

  # Each view, keyed by Tackler's names: "<project>/<view>".
  views = merge([
    for key, project in var.projects : {
      for name, view in project.views : "${key}/${name}" => merge(view, { project = project.number })
    }
  ]...)
}

resource "github_project" "this" {
  for_each = var.projects

  number            = each.value.number
  title             = each.value.title
  short_description = each.value.short_description
}

resource "github_project_status_options" "this" {
  for_each = { for key, project in var.projects : key => project if project.status_options != null }

  project = each.value.number
  options = each.value.status_options
}

resource "github_project_field" "this" {
  for_each = local.fields

  project = each.value.project
  name    = each.value.name
  options = each.value.options
}

resource "github_project_view" "this" {
  for_each = local.views

  # A view can be grouped by a field only once the project has it.
  depends_on = [github_project_field.this]

  project           = each.value.project
  name              = each.value.name
  layout            = each.value.layout
  filter            = each.value.filter
  group_by          = each.value.group_by
  vertical_group_by = each.value.vertical_group_by
  visible_fields    = each.value.visible_fields
}

output "projects" {
  description = "The managed projects, by Tackler's name for them."
  value       = github_project.this
}

output "status_options" {
  description = "The managed Status options, by Tackler's name for their project."
  value       = github_project_status_options.this
}

output "fields" {
  description = "The managed fields, by \"<project>/<field>\", both Tackler's names."
  value       = github_project_field.this
}

output "views" {
  description = "The managed views, by \"<project>/<view>\", both Tackler's names."
  value       = github_project_view.this
}
