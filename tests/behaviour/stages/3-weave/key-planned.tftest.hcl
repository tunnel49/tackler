# Scenario: The plan shows the key
# (openspec/specs/temporal-cloud/spec.md.)
# Runs with the repository's config/weave/. A plan runs no program. The Go test reads its text.

mock_provider "temporalcloud" {}
mock_provider "grafana" {}

# Plan's placeholders for Tackler's keys.
variables {
  token_temporal = "none"
  token_grafana  = "none"
  token_claude   = "none"
}

run "the_plan_shows_the_key" {
  command = plan
}
