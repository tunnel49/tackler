## ADDED Requirements

### Requirement: Renovate's log job may only write logs to our stack
The repository's configuration SHALL give Grafana Cloud an access policy `renovate-log`, for our stack `tunnel49` alone (its ID is `1978734`),
with the scope `logs:write` alone, and SHALL list no other policy beside it and `loom-builds`.

#### Scenario: The access policy of Renovate's log job
- **WHEN** the stage `3-weave` is applied with the repository's configuration and a stand-in provider
- **THEN** exactly two access policies are made, `loom-builds` and `renovate-log`
- **AND** `renovate-log` is for the stack `1978734` alone, with the scope `logs:write` alone

## MODIFIED Requirements

### Requirement: Loom's builds may only write traces and metrics to our stack
The repository's configuration SHALL give Grafana Cloud an access policy `loom-builds`, for our stack `tunnel49` alone (its ID is
`1978734`), with the scopes `traces:write` and `metrics:write` alone.

#### Scenario: The access policy of Loom's builds
- **WHEN** the stage `3-weave` is applied with the repository's configuration and a stand-in provider
- **THEN** the access policy `loom-builds` is made, for the stack `1978734` alone, with the scopes `traces:write` and
  `metrics:write` alone

### Requirement: Tackler makes and renews the builds' Grafana key
For each access policy the configuration lists, an Apply of `3-weave` SHALL make a key at Grafana that lasts 548 days and add it to the secret
`key_secret` names. A plan SHALL show the key as an object to create, with its secret and never its value, and SHALL replace it when the policy
or the secret changes and once a year, on 2 July.

#### Scenario: The plan shows the Grafana key
- **WHEN** the stage is planned with the repository's configuration
- **THEN** the plan creates one key for `loom-builds`, for the secret `grafana-write-key`, and one for `renovate-log`, for the secret
  `renovate-grafana-key`, and names the year each is for
