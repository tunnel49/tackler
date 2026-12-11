# repos — repo settings, topics, rulesets and environments.
# App tunnel49-tackler-repos: Administration write (the only module with it).
#
# Not called yet: the provider has no github_repo / github_ruleset / github_environment.
# This is the intended shape (docs/design.md, Resources).

terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
  }
}

variable "repos" {
  type = map(any)
  validation {
    condition = alltrue([for r in values(var.repos) : contains(["control", "product", "sandbox"], try(r.integrity_tier, ""))
    && contains(["public", "internal", "confidential", "restricted"], try(r.data_class, ""))])
    error_message = "Every repo needs integrity_tier (control, product or sandbox) and data_class (public, internal, confidential or restricted); docs/design.md, Classes."
  }
}

resource "github_repo" "this" {
  for_each = var.repos

  name        = each.key
  description = try(each.value.description, "")
  visibility  = try(each.value.visibility, "public")
  # Marking (docs/design.md, Marking what Tackler manages): the classes as custom properties,
  # and as topics too, which anyone can see and search, until every reader uses properties.
  properties = {
    managed-by     = "tackler"
    integrity-tier = each.value.integrity_tier
    data-class     = each.value.data_class
  }
  topics = distinct(concat(try(each.value.topics, []), [
    "tackler", "integrity-${each.value.integrity_tier}", "data-${each.value.data_class}",
  ]))
  is_template  = try(each.value.is_template, false)
  issue_policy = try(each.value.issue_policy, "collaborators") # GraphQL issue-creation policy

  # Values the read-only token can't see (#85) are kept from state during Plan, not read.
  merge = {
    squash_only            = true
    commit_title           = "PR_TITLE"
    commit_message         = "PR_BODY"
    delete_branch_on_merge = true
  }

  lifecycle {
    prevent_destroy = true
  }
}

resource "github_ruleset" "main" {
  for_each = var.repos

  repository      = github_repo.this[each.key].name
  name            = "loom-main"
  target_branch   = "main"
  required_checks = try(each.value.required_checks, ["ci", "pr-title", "audit"])
}
