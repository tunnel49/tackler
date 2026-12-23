# Scenario: A namespace taken out of the configuration
# (openspec/specs/temporal-cloud/spec.md.)
# Run 1 applies the stage with the repository's configuration. Run 2 applies the helper module
# take-namespaces-out/, which takes every namespace out of the copy's config/weave/temporal.yaml. Run 3 plans the stage
# again on run 1's state: that plan must fail. The Go test reads its message.

mock_provider "temporalcloud" {}

# Plan's placeholder for Tackler's key.
variables {
  token_temporal = "none"
}

run "apply_with_the_namespace" {
  command = apply

  # The key's module runs a program that calls Temporal and Google (its own tests: ../../temporal-key).
  override_module {
    target = module.key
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
