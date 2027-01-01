## MODIFIED Requirements

### Requirement: Our Grafana starts a Claude thread when an alert holds
An Apply of `3-weave` SHALL set up the receiver and the alerts the configuration lists in the Grafana of our stack, and SHALL do so again when
one of them changes or the configuration names a new day for the receiver's key. The repository's configuration SHALL have the receiver
`claude-thread`, at Claude's address for one scheduled task, and an alert for a run that ended badly and one for Renovate not having run for
eight days. The call SHALL tell Claude which alert holds.

#### Scenario: The plan shows the receiver and the alerts
- **WHEN** the stage is planned with the repository's configuration and a key for Claude
- **THEN** the plan sets up, for the stack `1978734`, the receiver with its address and the day its key was made, and exactly two alerts,
  `run-failed` and `renovate-missing`, each with its title and query
- **AND** the receiver's call holds one field, `text`, with Grafana's own message, which names the alert
- **AND** the plan doesn't hold the key
