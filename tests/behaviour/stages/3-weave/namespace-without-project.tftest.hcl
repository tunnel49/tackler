# Scenario: A namespace without a project
# (openspec/specs/temporal-cloud/spec.md.)
# Run 1 applies the helper module take-project-out/, which takes the project's ID out of the copy's
# config/weave/temporal.yaml. Run 2 plans the stage: that plan must fail. The Go test reads its message.

mock_provider "temporalcloud" {}
mock_provider "grafana" {}

# Plan's placeholders for Tackler's keys.
variables {
  token_temporal = "none"
  token_grafana  = "none"
  token_claude   = "none"
}

run "take_the_project_out" {
  command = apply

  module {
    source = "./tests/take-project-out"
  }
}

run "plan_without_the_project" {
  command = plan
}
