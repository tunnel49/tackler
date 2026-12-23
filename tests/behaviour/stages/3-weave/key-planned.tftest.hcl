# Scenario: The plan shows the key
# (openspec/specs/temporal-cloud/spec.md.)
# Runs with the repository's config/weave/. A plan runs no program. The Go test reads its text.

mock_provider "temporalcloud" {}

# Plan's placeholder for Tackler's key.
variables {
  token_temporal = "none"
}

run "the_plan_shows_the_key" {
  command = plan
}
