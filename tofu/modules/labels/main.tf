# labels — issue labels per repo. App tunnel49-tackler-labels: Issues write, nothing else.

terraform {
  required_providers {
    tackler = {
      source = "tunnel49.local/tunnel49/tackler"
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

resource "tackler_label" "this" {
  for_each = local.flat

  repository  = each.value.repo
  name        = each.value.name
  color       = each.value.color
  description = each.value.description
}
