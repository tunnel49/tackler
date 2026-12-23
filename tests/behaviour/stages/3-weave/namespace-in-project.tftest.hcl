# Scenario: The namespace is in the project
# (openspec/specs/temporal-cloud/spec.md.)
# Runs with the repository's config/weave/.

mock_provider "temporalcloud" {}

# The key's module runs a program that calls Temporal and Google (its own tests: ../../temporal-key).
override_module {
  target = module.key
}

# Plan's placeholder for Tackler's key.
variables {
  token_temporal = "none"
}

run "the_namespace_is_in_the_project" {
  command = apply

  assert {
    condition     = temporalcloud_namespace.this["loom"].project_id == yamldecode(file("../../config/weave/temporal.yaml")).project_id
    error_message = "the namespace loom isn't in the project the configuration gives"
  }
}
