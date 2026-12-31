# Scenario: The namespace is in the project
# (openspec/specs/temporal-cloud/spec.md.)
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

run "the_namespace_is_in_the_project" {
  command = apply

  assert {
    condition     = temporalcloud_namespace.this["loom"].project_id == yamldecode(file("../../config/weave/temporal.yaml")).project_id
    error_message = "the namespace loom isn't in the project the configuration gives"
  }
}
