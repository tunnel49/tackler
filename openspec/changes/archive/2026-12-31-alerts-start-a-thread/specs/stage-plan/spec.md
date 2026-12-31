## ADDED Requirements

### Requirement: Plan never holds Grafana's key for Claude
OpenTofu SHALL get the placeholder `none` as the input `token_claude` at Plan, whatever the environment held, and Plan SHALL read no secret.

#### Scenario: Plan gets a placeholder for the key for Claude
- **WHEN** a valid run is made with `TF_VAR_token_claude=example-claude-key` in its environment and `tofu/2-project-factory/` declares `token_claude`
- **THEN** the stage is planned, and OpenTofu gets `none`, and nothing else, as `token_claude`
- **AND** no secret is read
