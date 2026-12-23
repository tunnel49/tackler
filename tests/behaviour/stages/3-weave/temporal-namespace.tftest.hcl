# Scenario: The namespace loom and its one account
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

run "the_namespace_loom_and_its_one_account" {
  command = apply

  assert {
    condition = [for n in values(temporalcloud_namespace.this) : {
      name = n.name, regions = n.regions, api_key_auth = n.api_key_auth, retention_days = n.retention_days, protected = n.namespace_lifecycle.enable_delete_protection
    }] == [{ name = "loom", regions = tolist(["gcp-europe-west3"]), api_key_auth = true, retention_days = 90, protected = true }]
    error_message = "the stage doesn't make exactly the namespace loom in gcp-europe-west3, with API keys, 90 days of history and delete protection"
  }
  assert {
    condition = [for a in values(temporalcloud_service_account.this) : {
      name = a.name, namespace = a.namespace_scoped_access.namespace_id, permission = a.namespace_scoped_access.permission
    }] == [{ name = "loom-build", namespace = temporalcloud_namespace.this["loom"].id, permission = "write" }]
    error_message = "the stage doesn't make exactly the service account loom-build, scoped to the namespace loom with write"
  }
}
