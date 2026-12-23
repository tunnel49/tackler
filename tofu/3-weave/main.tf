# What weave has at Temporal Cloud (config/weave/temporal.yaml): its namespaces, and the service
# accounts scoped to each, with their keys. The provider would keep a key in the state, so Tackler's own
# program makes them (docs/decisions/0002-temporal-provider/adr.md).
locals {
  temporal   = yamldecode(file("${path.module}/../../config/weave/temporal.yaml"))
  namespaces = local.temporal.namespaces
  project_id = try(local.temporal.project_id, null)
  accounts = merge([
    for namespace, n in local.namespaces : {
      for account, a in try(n.service_accounts, {}) : "${namespace}/${account}" => {
        namespace = namespace, name = account, permission = a.permission, key_secret = a.key_secret
      }
    }
  ]...)
}

# At Plan the key is a placeholder: the plan reads nothing at Temporal.
provider "temporalcloud" {
  api_key = var.token_temporal
}

resource "temporalcloud_namespace" "this" {
  for_each       = local.namespaces
  name           = each.key
  project_id     = local.project_id
  regions        = [each.value.region]
  retention_days = each.value.retention_days
  api_key_auth   = true
  # Temporal's own protection, beside prevent_destroy: against a delete in its console.
  namespace_lifecycle = {
    enable_delete_protection = true
  }
  lifecycle {
    prevent_destroy = true
    # Without an ID the provider takes the account's default project.
    precondition {
      condition     = try(length(local.project_id) > 0, false)
      error_message = "config/weave/temporal.yaml gives no project_id: the ID of weave's project at Temporal Cloud."
    }
  }
}

resource "temporalcloud_service_account" "this" {
  for_each = local.accounts
  name     = each.value.name
  namespace_scoped_access = {
    namespace_id = temporalcloud_namespace.this[each.value.namespace].id
    permission   = each.value.permission
  }
}

module "key" {
  source   = "./modules/key"
  for_each = local.accounts
  name     = each.value.name
  account  = temporalcloud_service_account.this[each.key].id
  secret   = each.value.key_secret
}
