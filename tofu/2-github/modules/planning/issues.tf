# The organization's issue types and issue fields, keyed by Tackler's own names. Neither is ever
# deleted on GitHub: one taken out of the configuration is only forgotten.

variable "issues" {
  description = "The issue types and issue fields, each by Tackler's name for it (config/github/issues.yaml)."
  type = object({
    types = optional(map(object({
      name        = string
      color       = string
      description = optional(string, "")
      enabled     = optional(bool, true)
    })), {})
    fields = optional(map(object({
      name        = string
      description = optional(string, "")
      options = list(object({
        name        = string
        color       = string
        description = optional(string, "")
      }))
    })), {})
  })

  # GitHub refuses longer texts than these, and only at the Apply.
  validation {
    condition     = alltrue([for f in var.issues.fields : length(f.description) <= 100])
    error_message = "GitHub takes an issue field's description of at most 100 characters: ${join(", ", [for f in var.issues.fields : f.name if length(f.description) > 100])}"
  }

  validation {
    condition     = alltrue(flatten([for f in var.issues.fields : [for o in f.options : length(o.name) <= 50]]))
    error_message = "GitHub takes a name of an issue field's option of at most 50 characters: ${join(", ", flatten([for f in var.issues.fields : [for o in f.options : o.name if length(o.name) > 50]]))}"
  }
}

resource "github_issue_type" "this" {
  for_each = var.issues.types

  name        = each.value.name
  color       = each.value.color
  description = each.value.description
  enabled     = each.value.enabled
}

resource "github_issue_field" "this" {
  for_each = var.issues.fields

  name        = each.value.name
  description = each.value.description
  options     = each.value.options
}

output "issue_types" {
  description = "The managed issue types, by Tackler's name for them."
  value       = github_issue_type.this
}

output "issue_fields" {
  description = "The managed issue fields, by Tackler's name for them."
  value       = github_issue_field.this
}
