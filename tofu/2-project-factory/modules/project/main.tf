# project: one project of a unit: its random ID, the project in the unit's folder, linked to
# billing, and its APIs. One module per project entry, so that a rename moves all of it with
# one moved block (tofu/2-project-factory/maintenance.tf).

variable "unit" {
  type = string
}

variable "name" {
  description = "The project's name in config/gcp/project-factory/."
  type        = string
}

variable "folder_id" {
  description = "The unit's folder ID, as stage 0 hands it on."
  type        = string
}

variable "billing_account" {
  type = string
}

variable "apis" {
  type = list(string)
}

variable "integrity_tier" {
  type = string
}

variable "data_class" {
  type = string
}

variable "kms" {
  description = "FAST's kms: keyrings: ring → { location, keys: key → { iam: role → members } }."
  type = object({
    keyrings = optional(map(object({
      location = string
      keys = optional(map(object({
        iam = optional(map(list(string)), {})
      })), {})
    })), {})
  })
  default = {}
}

# The random part of the project's ID: made at the first apply, kept in state for the
# project's life.
resource "random_string" "id" {
  length  = 6
  lower   = true
  numeric = true
  upper   = false
  special = false
}

resource "google_project" "this" {
  project_id      = "t49-${random_string.id.result}"
  name            = "t49-${var.unit}-${var.name}"
  folder_id       = var.folder_id
  billing_account = var.billing_account

  labels = {
    "managed-by"     = "tackler"
    "tackler-stage"  = "2-project-factory"
    "tackler-unit"   = var.unit
    "tackler-role"   = var.name
    "integrity-tier" = var.integrity_tier
    "data-class"     = var.data_class
  }

  # A plan that would destroy or replace a project fails, naming it.
  lifecycle {
    prevent_destroy = true
  }
}

# Each listed API, one object per API.
resource "google_project_service" "this" {
  for_each = toset(var.apis)
  project  = google_project.this.project_id
  service  = each.value

  # An API taken out of the configuration, or destroyed with its object, stays on, and so do
  # the APIs that depend on it.
  disable_on_destroy         = false
  disable_dependent_services = false
}

variable "secrets" {
  description = "In the form of FAST's secret-manager module: secret → { global_replica_locations: location → null, iam: role → members }."
  type = map(object({
    global_replica_locations = map(string)
    iam                      = optional(map(list(string)), {})
  }))
  default = {}
}

variable "workload_identity_pools" {
  description = "FAST's workload_identity_pools: pool → { providers: provider → { identity_provider: { oidc: { template: github } }, attribute_condition, attribute_mapping } }."
  type = map(object({
    providers = optional(map(object({
      identity_provider = object({
        oidc = object({
          template = string
        })
      })
      attribute_condition = optional(string)
      attribute_mapping   = optional(map(string), {})
    })), {})
  }))
  default = {}
}

# Each listed workload identity pool, and in it each provider, as FAST's project module makes
# them (v61.0.0, identity-providers-defs.tf): template github is GitHub Actions' issuer and
# FAST's attribute mapping for it, merged with the provider's own attribute_mapping; the
# condition is the provider's attribute_condition as written.
locals {
  github_mapping = {
    "google.subject"             = "assertion.sub"
    "attribute.sub"              = "assertion.sub"
    "attribute.actor"            = "assertion.actor"
    "attribute.repository"       = "assertion.repository"
    "attribute.repository_owner" = "assertion.repository_owner"
    "attribute.ref"              = "assertion.ref"
    "attribute.fast_sub"         = "\"repo:\" + assertion.repository + \":ref:\" + assertion.ref"
    "attribute.workflow"         = "assertion.workflow"
    "attribute.job_workflow_ref" = "assertion.job_workflow_ref"
    "attribute.event_name"       = "assertion.event_name"
    "attribute.pr_review_sub"    = "\"event:\" + assertion.event_name + \":workflow:\" + assertion.workflow"
  }
  providers = merge([
    for pool, p in var.workload_identity_pools : { for name, v in p.providers : "${pool}/${name}" => merge(v, { pool = pool, name = name }) }
  ]...)
}

resource "google_iam_workload_identity_pool" "this" {
  for_each                  = var.workload_identity_pools
  project                   = google_project.this.project_id
  workload_identity_pool_id = each.key
  display_name              = each.key
  depends_on                = [google_project_service.this]
}

resource "google_iam_workload_identity_pool_provider" "this" {
  for_each                           = local.providers
  project                            = google_project.this.project_id
  workload_identity_pool_id          = google_iam_workload_identity_pool.this[each.value.pool].workload_identity_pool_id
  workload_identity_pool_provider_id = each.value.name
  display_name                       = each.value.name
  attribute_mapping                  = merge(local.github_mapping, each.value.attribute_mapping)
  attribute_condition                = each.value.attribute_condition
  oidc {
    issuer_uri = "https://token.actions.githubusercontent.com"
  }
}

output "pools" {
  description = "The project's workload identity pools, by name."
  value       = google_iam_workload_identity_pool.this
}

output "providers" {
  description = "The project's workload identity providers, by <pool>/<provider>."
  value       = google_iam_workload_identity_pool_provider.this
}

# Each listed key ring and key, named t49-<6 random> (opaque, kept: docs/fast.md); what a key is
# for is its label tackler-role, <ring>-<key>.
locals {
  keys = merge([
    for ring, r in var.kms.keyrings : { for key, k in r.keys : "${ring}/${key}" => { ring = ring, key = key, iam = k.iam } }
  ]...)

  # Each key's and each secret's grants, one per role and member.
  key_grants = merge([
    for key, k in local.keys : merge([
      for role, members in k.iam : { for m in members : "${key} ${role} ${m}" => { key = key, role = role, member = m } }
    ]...)
  ]...)
  secret_grants = merge([
    for secret, s in var.secrets : merge([
      for role, members in s.iam : { for m in members : "${secret} ${role} ${m}" => { secret = secret, role = role, member = m } }
    ]...)
  ]...)

  # Each listed member as Google knows it. $github_environment:<pool>/<owner>/<repo>:<env> is the
  # runs of that GitHub environment the project's pool admits (attribute.repo_env); any other member
  # is granted as written.
  members = {
    for m in distinct([for g in concat(values(local.key_grants), values(local.secret_grants)) : g.member]) : m => (
      !startswith(m, "$github_environment:") ? m : format(
        "principalSet://iam.googleapis.com/projects/%s/locations/global/workloadIdentityPools/%s/attribute.repo_env/%s",
        google_project.this.number,
        google_iam_workload_identity_pool.this[regex("^[^:]+:([^/]+)/", m)[0]].workload_identity_pool_id,
        regex("^[^/]+/(.+)$", m)[0],
      )
    )
  }
}

resource "random_string" "key_ring" {
  for_each = var.kms.keyrings
  length   = 6
  lower    = true
  numeric  = true
  upper    = false
  special  = false
}

resource "google_kms_key_ring" "this" {
  for_each   = var.kms.keyrings
  project    = google_project.this.project_id
  name       = "t49-${random_string.key_ring[each.key].result}"
  location   = each.value.location
  depends_on = [google_project_service.this]

  lifecycle {
    prevent_destroy = true
  }
}

resource "random_string" "key" {
  for_each = local.keys
  length   = 6
  lower    = true
  numeric  = true
  upper    = false
  special  = false
}

resource "google_kms_crypto_key" "this" {
  for_each = local.keys
  name     = "t49-${random_string.key[each.key].result}"
  key_ring = google_kms_key_ring.this[each.value.ring].id
  purpose  = "ENCRYPT_DECRYPT"

  version_template {
    algorithm = "GOOGLE_SYMMETRIC_ENCRYPTION"
  }

  labels = {
    "managed-by"    = "tackler"
    "tackler-stage" = "2-project-factory"
    "tackler-role"  = "${each.value.ring}-${each.value.key}"
  }

  lifecycle {
    prevent_destroy = true
  }
}

resource "google_kms_crypto_key_iam_member" "this" {
  for_each      = local.key_grants
  crypto_key_id = google_kms_crypto_key.this[each.value.key].id
  role          = each.value.role
  member        = local.members[each.value.member]
}

# Each listed secret, named as listed. Its value is a version, added by hand: a version declared here,
# or read, would put the value in a plan or state.
resource "google_secret_manager_secret" "this" {
  for_each  = var.secrets
  project   = google_project.this.project_id
  secret_id = each.key

  # The organization's policy allows only EU locations, so a secret names its own.
  replication {
    user_managed {
      dynamic "replicas" {
        for_each = each.value.global_replica_locations
        content {
          location = replicas.key
        }
      }
    }
  }

  labels = {
    "managed-by"    = "tackler"
    "tackler-stage" = "2-project-factory"
    "tackler-role"  = each.key
  }

  depends_on = [google_project_service.this]

  lifecycle {
    prevent_destroy = true
  }
}

resource "google_secret_manager_secret_iam_member" "this" {
  for_each  = local.secret_grants
  project   = google_project.this.project_id
  secret_id = google_secret_manager_secret.this[each.value.secret].id
  role      = each.value.role
  member    = local.members[each.value.member]
}

output "secrets" {
  description = "The project's secrets, by name."
  value       = google_secret_manager_secret.this
}

output "secret_grants" {
  description = "The grants on the project's secrets."
  value       = google_secret_manager_secret_iam_member.this
}

output "key_grants" {
  description = "The grants on the project's keys."
  value       = google_kms_crypto_key_iam_member.this
}

output "key_rings" {
  description = "The project's key rings, by their name in its configuration."
  value       = google_kms_key_ring.this
}

output "keys" {
  description = "The project's keys, by <ring>/<key> in its configuration."
  value       = google_kms_crypto_key.this
}

output "project" {
  description = "The project."
  value       = google_project.this
}
