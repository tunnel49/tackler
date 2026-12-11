# planning — org issue types, the Loom Project and which repos are linked to it.
# App tunnel49-tackler-planning: org Issue types write, org Projects write.
#
# Not called yet: the provider has no tackler_issue_type / tackler_project. Intended shape.

terraform {
  required_providers {
    tackler = {
      source = "tunnel49.local/tunnel49/tackler"
    }
  }
}

variable "repos" {
  type = map(any)
}

resource "tackler_issue_type" "this" {
  for_each = { Task = "yellow", Bug = "red", Feature = "blue", Proposal = "purple" }

  name  = each.key
  color = each.value
}

resource "tackler_project" "loom" {
  title        = "Loom"
  linked_repos = [for name, r in var.repos : name if try(r.on_project, true)]
}
