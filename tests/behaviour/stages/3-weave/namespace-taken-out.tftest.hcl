# Scenario: A namespace taken out of the configuration
# (openspec/specs/temporal-cloud/spec.md.)
# Run 1 applies the stage with the repository's configuration. Run 2 applies the helper module
# take-namespaces-out/, which takes every namespace out of the copy's config/weave/temporal.yaml. Run 3 plans the stage
# again on run 1's state: that plan must fail. The Go test reads its message.

mock_provider "temporalcloud" {}
mock_provider "grafana" {}

# Plan's placeholders for Tackler's keys.
variables {
  token_temporal = "none"
  token_grafana  = "none"
  token_claude   = "none"
}

run "apply_with_the_namespace" {
  command = apply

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
}

run "take_the_namespace_out" {
  command = apply

  module {
    source = "./tests/take-namespaces-out"
  }
}

run "plan_without_the_namespace" {
  command = plan
}
