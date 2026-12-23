# unit: one unit's projects (modules/project, one per entry), in the unit's folder, linked to
# billing.

variable "unit" {
  type = string
}

variable "folder_id" {
  description = "The unit's folder ID, as stage 0 hands it on."
  type        = string
}

variable "billing_account" {
  type = string
}

variable "projects" {
  description = "name → { services, integrity_tier, data_class }, from config/gcp/project-factory/ (folders/<unit>/<name>.yaml)."
  type = map(object({
    services                = optional(list(string), [])
    integrity_tier          = string
    data_class              = string
    kms                     = optional(any, {})
    secrets                 = optional(any, {})
    workload_identity_pools = optional(any, {})
  }))

  validation {
    condition     = alltrue([for name in keys(var.projects) : can(regex("^[a-z][a-z0-9-]*$", name))])
    error_message = "unit ${var.unit}, projects ${join(", ", [for name in keys(var.projects) : name if !can(regex("^[a-z][a-z0-9-]*$", name))])}: a name is lowercase letters, digits and dashes, starting with a letter."
  }

  # Main's classes (locals.allowed).
  validation {
    condition     = alltrue([for p in values(var.projects) : contains(local.allowed.integrity_tier, p.integrity_tier)])
    error_message = "unit ${var.unit}, projects ${join(", ", [for name, p in var.projects : name if !contains(local.allowed.integrity_tier, p.integrity_tier)])}: the integrity tier is not one of ${join(", ", local.allowed.integrity_tier)}."
  }

  validation {
    condition     = alltrue([for p in values(var.projects) : contains(local.allowed.data_class, p.data_class)])
    error_message = "unit ${var.unit}, projects ${join(", ", [for name, p in var.projects : name if !contains(local.allowed.data_class, p.data_class)])}: the data class is not one of ${join(", ", local.allowed.data_class)}."
  }
}

locals {
  # The classes a project may have, as main allows them.
  allowed = {
    integrity_tier = ["control", "product", "sandbox"]
    data_class     = ["public", "internal", "confidential", "restricted"]
  }
}

# Each project, its ID and its APIs (modules/project), by name.
module "project" {
  source   = "../project"
  for_each = var.projects

  unit            = var.unit
  name            = each.key
  folder_id       = var.folder_id
  billing_account = var.billing_account
  apis            = each.value.services
  integrity_tier  = each.value.integrity_tier
  data_class      = each.value.data_class
  kms             = each.value.kms
  secrets         = each.value.secrets

  workload_identity_pools = each.value.workload_identity_pools
}

output "projects" {
  description = "The unit's projects, by name."
  value       = { for name, p in module.project : name => p.project }
}

output "key_rings" {
  description = "The unit's key rings, by <project>/<ring>."
  value       = merge([for name, p in module.project : { for ring, r in p.key_rings : "${name}/${ring}" => r }]...)
}

output "keys" {
  description = "The unit's keys, by <project>/<ring>/<key>."
  value       = merge([for name, p in module.project : { for key, k in p.keys : "${name}/${key}" => k }]...)
}

output "pools" {
  description = "The unit's workload identity pools, by <project>/<pool>."
  value       = merge([for name, p in module.project : { for pool, v in p.pools : "${name}/${pool}" => v }]...)
}

output "providers" {
  description = "The unit's workload identity providers, by <project>/<pool>/<provider>."
  value       = merge([for name, p in module.project : { for k, v in p.providers : "${name}/${k}" => v }]...)
}

output "key_grants" {
  description = "The grants on the unit's keys, by <project> <ring>/<key> <role> <member>."
  value       = merge([for name, p in module.project : { for k, v in p.key_grants : "${name} ${k}" => v }]...)
}

output "secrets" {
  description = "The unit's secrets, by <project>/<secret>."
  value       = merge([for name, p in module.project : { for secret, s in p.secrets : "${name}/${secret}" => s }]...)
}

output "secret_grants" {
  description = "The grants on the unit's secrets, by <project> <secret> <role> <member>."
  value       = merge([for name, p in module.project : { for k, v in p.secret_grants : "${name} ${k}" => v }]...)
}
