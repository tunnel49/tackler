## MODIFIED Requirements

### Requirement: Stage 0 makes the secrets for Tackler's own keys, never a version
Stage 0 SHALL make the Secret Manager secrets `temporal-admin-key`, `grafana-admin-key` and `claude-thread-key` in the seed project, kept in
the stage's location, and no version of them: the keys are added by hand.

#### Scenario: The secrets for Tackler's own keys are planned without a value
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the secrets `temporal-admin-key`, `grafana-admin-key` and `claude-thread-key` are planned in the seed project the inputs name, replicated only in the location the inputs name
- **AND** no secret version is planned
