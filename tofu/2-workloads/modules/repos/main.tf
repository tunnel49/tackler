# repos: settings of existing repositories, with the repos module's own credential.
# Keyed by repository name. It never creates or deletes a repository.

terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
  }
}

variable "repos" {
  description = "Repository name to its settings."
  type = map(object({
    delete_branch_on_merge       = bool
    pull_request_creation_policy = optional(string)
  }))
}

resource "github_repository_settings" "this" {
  for_each = var.repos

  repository                   = each.key
  delete_branch_on_merge       = each.value.delete_branch_on_merge
  pull_request_creation_policy = each.value.pull_request_creation_policy
}

output "settings" {
  description = "The managed repository settings, by repository name."
  value       = github_repository_settings.this
}
