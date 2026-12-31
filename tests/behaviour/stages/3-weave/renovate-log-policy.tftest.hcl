# Scenario: The access policy of Renovate's log job
# (openspec/specs/grafana-cloud/spec.md.)
# Runs with the repository's config/weave/.

mock_provider "temporalcloud" {}
mock_provider "grafana" {}

# The keys' modules run programs that call Temporal, Grafana and Google (their own tests: ../../temporal-key, ../../grafana-key).
override_module {
  target = module.key
}
override_module {
  target = module.grafana_key
}
override_module {
  target = module.grafana_repository
}
override_module {
  target = module.grafana_alerts
}

# Plan's placeholders for Tackler's keys.
variables {
  token_temporal = "none"
  token_grafana  = "none"
  token_claude   = "none"
}

run "the_access_policy_of_renovates_log_job" {
  command = apply

  assert {
    condition     = toset([for p in values(grafana_cloud_access_policy.this) : p.name]) == toset(["loom-builds", "renovate-log"])
    error_message = "the stage doesn't make exactly the access policies loom-builds and renovate-log"
  }
  assert {
    condition = [for p in values(grafana_cloud_access_policy.this) : {
      name = p.name, region = p.region, scopes = tolist(p.scopes), realms = [for r in p.realm : { type = r.type, identifier = r.identifier, labels = length(r.label_policy) }]
    } if p.name == "renovate-log"] == [{ name = "renovate-log", region = "prod-eu-west-2", scopes = tolist(["logs:write"]), realms = [{ type = "stack", identifier = "1978734", labels = 0 }] }]
    error_message = "the stage doesn't make the access policy renovate-log, for the stack 1978734 alone, with the scope logs:write alone"
  }
}
