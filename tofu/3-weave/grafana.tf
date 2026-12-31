# What weave has at Grafana Cloud (config/weave/grafana.yaml): its access policies, with their keys. As at
# Temporal, the provider would keep a key in the state, so Tackler's own program makes them
# (docs/decisions/0010-tackler-makes-grafana-keys/adr.md).
locals {
  grafana = yamldecode(file("${path.module}/../../config/weave/grafana.yaml"))
}

# At Plan the key is a placeholder: the plan reads nothing at Grafana.
provider "grafana" {
  cloud_access_policy_token = var.token_grafana
}

resource "grafana_cloud_access_policy" "this" {
  for_each = local.grafana.access_policies
  name     = each.key
  region   = local.grafana.stack.region
  scopes   = each.value.scopes
  realm {
    type       = "stack"
    identifier = local.grafana.stack.id
  }
}

module "grafana_key" {
  source   = "./modules/grafana-key"
  for_each = local.grafana.access_policies
  name     = each.key
  policy   = grafana_cloud_access_policy.this[each.key].policy_id
  region   = local.grafana.stack.region
  secret   = each.value.key_secret
}

# The dashboards are files in a repository, which Grafana reads itself (docs/decisions/0011-grafana-reads-dashboards-from-git/adr.md).
module "grafana_repository" {
  source     = "./modules/grafana-repository"
  for_each   = local.grafana.dashboards
  stack      = { name = local.grafana.stack.name, id = local.grafana.stack.id }
  name       = each.key
  repository = each.value
}

# Alerts can't be read from a repository, and Grafana's provider would need a lasting token to our Grafana.
module "grafana_alerts" {
  source   = "./modules/grafana-alerts"
  stack    = { name = local.grafana.stack.name, id = local.grafana.stack.id }
  receiver = local.grafana.receiver
  alerts   = local.grafana.alerts
}
