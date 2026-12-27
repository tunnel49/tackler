## REMOVED Requirements

### Requirement: Loom's builds may only write traces to our stack
**Reason**: Loom also sends the scores of the project's pillars, which have to be kept as metrics.
**Migration**: replaced by "Loom's builds may only write traces and metrics to our stack".

## ADDED Requirements

### Requirement: Loom's builds may only write traces and metrics to our stack
The repository's configuration SHALL give Grafana Cloud exactly one access policy, `loom-builds`, for our stack `tunnel49` alone (its ID is
`1978734`), with the scopes `traces:write` and `metrics:write` alone.

#### Scenario: The access policy of Loom's builds
- **WHEN** the stage `3-weave` is applied with the repository's configuration and a stand-in provider
- **THEN** exactly one access policy is made, `loom-builds`, for the stack `1978734` alone, with the scopes `traces:write` and
  `metrics:write` alone
