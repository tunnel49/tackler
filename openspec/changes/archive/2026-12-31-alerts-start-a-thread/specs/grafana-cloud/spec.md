## ADDED Requirements

### Requirement: Our Grafana starts a Claude thread when an alert holds
An Apply of `3-weave` SHALL set up the receiver and the alerts the configuration lists in the Grafana of our stack, and SHALL do so again when
one of them changes or the configuration names a new day for the receiver's key. The repository's configuration SHALL have the receiver
`claude-thread`, at Claude's address for one scheduled task, and an alert for a run that ended badly and one for Renovate not having run for
eight days.

#### Scenario: The plan shows the receiver and the alerts
- **WHEN** the stage is planned with the repository's configuration and a key for Claude
- **THEN** the plan sets up, for the stack `1978734`, the receiver with its address and the day its key was made, and exactly two alerts,
  `run-failed` and `renovate-missing`, each with its title and query
- **AND** the plan doesn't hold the key

### Requirement: No key to Claude is in the state
The stage `3-weave` SHALL take the key to Claude only as an ephemeral, sensitive input, so that it is never in code, plan or state.

#### Scenario: The stage keeps no key to Claude
- **WHEN** the code of stage `3-weave` is read
- **THEN** its input `token_claude` is declared with `ephemeral = true` and `sensitive = true`
