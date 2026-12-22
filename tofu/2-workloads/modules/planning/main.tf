# planning: the organization's existing GitHub Projects, with the planning module's own
# credential. Keyed by Tackler's own name for the project, so a new title is an update. It never
# creates or deletes a project.

terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
  }
}

variable "projects" {
  description = "Tackler's name for a project to its number, title and short description."
  type = map(object({
    number            = number
    title             = string
    short_description = optional(string, "")
  }))
}

resource "github_project" "this" {
  for_each = var.projects

  number            = each.value.number
  title             = each.value.title
  short_description = each.value.short_description
}

output "projects" {
  description = "The managed projects, by Tackler's name for them."
  value       = github_project.this
}
