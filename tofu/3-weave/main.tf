# What weave has at Temporal Cloud (config/weave/temporal.yaml): its namespaces, and the service
# accounts scoped to each. API keys aren't made here: the provider would keep them in the state
# (docs/decisions/0002-temporal-provider/adr.md).
locals {
  namespaces = yamldecode(file("${path.module}/../../config/weave/temporal.yaml")).namespaces
  accounts = merge([
    for namespace, n in local.namespaces : {
      for account, permission in try(n.service_accounts, {}) : "${namespace}/${account}" => {
        namespace = namespace, name = account, permission = permission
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
  regions        = [each.value.region]
  retention_days = each.value.retention_days
  api_key_auth   = true
  # Temporal's own protection, beside prevent_destroy: against a delete in its console.
  namespace_lifecycle = {
    enable_delete_protection = true
  }
  lifecycle {
    prevent_destroy = true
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
