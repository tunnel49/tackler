# Scenario: The plan shows the receiver and the alerts
# (openspec/specs/grafana-cloud/spec.md.)
# Runs with the repository's config/weave/. A plan runs no program. The Go test reads its text.

mock_provider "temporalcloud" {}
mock_provider "grafana" {}

# Plan's placeholders for Tackler's keys, but a value for Claude's: it may not be in the plan.
variables {
  token_temporal = "none"
  token_grafana  = "none"
  token_claude   = "example-claude-key"
}

run "the_plan_shows_the_receiver_and_the_alerts" {
  command = plan
}
