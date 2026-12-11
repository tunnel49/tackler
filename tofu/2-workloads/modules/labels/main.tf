# labels — issue labels per repo. App tunnel49-tackler-labels: Issues write, nothing else.
# Keyed by "<repo>/<name>": a rename needs a moved block (tofu/2-workloads/moved.tf).

terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
  }
}

variable "labels" {
  description = "Map of repo name to a map of label name to { color, description }."
  type = map(map(object({
    color       = string
    description = optional(string, "")
  })))
}

locals {
  flat = merge([
    for repo, set in var.labels : {
      for name, l in set : "${repo}/${name}" => merge(l, { repo = repo, name = name })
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
