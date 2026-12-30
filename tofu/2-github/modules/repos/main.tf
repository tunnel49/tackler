# repos: settings, rulesets and environments of repositories, and the new repositories themselves, with the repos
# module's own credential. Keyed by repository name. It creates only a repository with `create`, and
# never deletes one.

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
    create = optional(object({
      visibility = string
      template   = optional(string)
    }))
    delete_branch_on_merge       = bool
    pull_request_creation_policy = optional(string)
    squash_merge_commit_title    = optional(string)
    squash_merge_commit_message  = optional(string)
    merge_commit_title           = optional(string)
    merge_commit_message         = optional(string)
    has_wiki                     = optional(bool)
    allow_squash_merge           = optional(bool)
    allow_merge_commit           = optional(bool)
    allow_rebase_merge           = optional(bool)
    allow_auto_merge             = optional(bool)
    issue_creation_policy        = optional(string)
    topics                       = optional(set(string))
  }))
}

resource "github_repository" "this" {
  for_each = { for name, repo in var.repos : name => repo.create if repo.create != null }

  name       = each.key
  visibility = each.value.visibility
  template   = each.value.template
}

resource "github_repository_settings" "this" {
  for_each = var.repos

  repository                   = each.key
  delete_branch_on_merge       = each.value.delete_branch_on_merge
  pull_request_creation_policy = each.value.pull_request_creation_policy
  squash_merge_commit_title    = each.value.squash_merge_commit_title
  squash_merge_commit_message  = each.value.squash_merge_commit_message
  merge_commit_title           = each.value.merge_commit_title
  merge_commit_message         = each.value.merge_commit_message
  has_wiki                     = each.value.has_wiki
  allow_squash_merge           = each.value.allow_squash_merge
  allow_merge_commit           = each.value.allow_merge_commit
  allow_rebase_merge           = each.value.allow_rebase_merge
  allow_auto_merge             = each.value.allow_auto_merge
  issue_creation_policy        = each.value.issue_creation_policy
  topics                       = each.value.topics

  depends_on = [github_repository.this] # a new repository has to exist first
}

variable "rulesets" {
  description = "Repository name to its own rulesets, each by its name."
  type = map(map(object({
    include            = list(string)
    rules              = optional(list(string), [])
    required_checks    = optional(map(number), {})
    require_up_to_date = optional(bool)
    merge_queue = optional(object({
      merge_method                      = string
      grouping_strategy                 = string
      max_entries_to_build              = number
      max_entries_to_merge              = number
      min_entries_to_merge              = number
      min_entries_to_merge_wait_minutes = number
      check_response_timeout_minutes    = number
    }))
  })))
}

resource "github_repository_ruleset" "this" {
  for_each = merge([
    for repository, rulesets in var.rulesets : {
      for name, ruleset in rulesets : "${repository}/${name}" => merge(ruleset, { repository = repository, name = name })
    }
  ]...)

  repository         = each.value.repository
  name               = each.value.name
  include            = each.value.include
  rules              = each.value.rules
  required_checks    = each.value.required_checks
  require_up_to_date = each.value.require_up_to_date
  merge_queue        = each.value.merge_queue

  depends_on = [github_repository.this] # a new repository has to exist first
}

variable "environments" {
  description = "Repository name to its environments, each by its name."
  type = map(map(object({
    reviewers           = list(string)
    prevent_self_review = bool
    admins_can_bypass   = bool
    branches            = list(string) # null is every branch
  })))
}

resource "github_repository_environment" "this" {
  for_each = merge([
    for repository, environments in var.environments : {
      for name, environment in environments : "${repository}/${name}" => merge(environment, { repository = repository, name = name })
    }
  ]...)

  repository          = each.value.repository
  name                = each.value.name
  reviewers           = each.value.reviewers
  prevent_self_review = each.value.prevent_self_review
  admins_can_bypass   = each.value.admins_can_bypass
  branches            = each.value.branches

  depends_on = [github_repository.this] # a new repository has to exist first
}

output "created" {
  description = "The repositories Tackler creates, by name."
  value       = github_repository.this
}

output "settings" {
  description = "The managed repository settings, by repository name."
  value       = github_repository_settings.this
}

output "rulesets" {
  description = "The managed rulesets, by <repository>/<name>."
  value       = github_repository_ruleset.this
}

output "environments" {
  description = "The managed environments, by <repository>/<name>."
  value       = github_repository_environment.this
}
