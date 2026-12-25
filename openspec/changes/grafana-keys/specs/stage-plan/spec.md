## ADDED Requirements

### Requirement: Plan never holds Tackler's Grafana key
OpenTofu SHALL get the placeholder `none` as the input `token_grafana` at Plan, whatever the environment held, and Plan SHALL read no secret.

#### Scenario: Plan gets a placeholder for the Grafana key
- **WHEN** a valid run is made with `TF_VAR_token_grafana=example-grafana-key` in its environment and `tofu/2-project-factory/` declares `token_grafana`
- **THEN** the stage is planned, and OpenTofu gets `none`, and nothing else, as `token_grafana`
- **AND** no secret is read
