# labels: each repository's issue labels, with the labels module's own credential.
# Keyed by "<repository>/<name>", so a rename needs a moved block in tofu/2-workloads/.

terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
  }
}

variable "labels" {
  description = "Repository name to a map of label name to { color, description }."
  type = map(map(object({
    color       = string
    description = optional(string, "")
  })))
}

locals {
  flat = merge([
    for repo, set in var.labels : {
      for name, l in set : "${repo}/${name}" => { repo = repo, name = name, color = l.color, description = l.description }
    }
  ]...)
}

resource "github_label" "this" {
  for_each = local.flat

  repository  = each.value.repo
  name        = each.value.name
  color       = each.value.color
  description = each.value.description
}

output "labels" {
  description = "The managed labels, by \"<repository>/<name>\"."
  value       = github_label.this
}
