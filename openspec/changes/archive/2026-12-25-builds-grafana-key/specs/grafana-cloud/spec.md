## ADDED Requirements

### Requirement: Loom's builds may only write traces to our stack
The repository's configuration SHALL give Grafana Cloud exactly one access policy, `loom-builds`, for our stack `tunnel49` alone (its ID is
`1978734`), with the scope `traces:write` alone.

#### Scenario: The access policy of Loom's builds
- **WHEN** the stage `3-weave` is applied with the repository's configuration and a stand-in provider
- **THEN** exactly one access policy is made, `loom-builds`, for the stack `1978734` alone, with the scope `traces:write` alone

### Requirement: Tackler makes and renews the builds' Grafana key
For each access policy the configuration lists, an Apply of `3-weave` SHALL make a key at Grafana that lasts 548 days and add it to the secret
`key_secret` names. A plan SHALL show the key as an object to create, with its secret and never its value, and SHALL replace it when the policy
or the secret changes and once a year, on 2 July.

#### Scenario: The plan shows the Grafana key
- **WHEN** the stage is planned with the repository's configuration
- **THEN** the plan creates one key for `loom-builds`, for Loom's secret `grafana-write-key`, and names the year it is for

### Requirement: No Grafana key is in the state
The stage `3-weave` SHALL make nothing but access policies with Grafana's provider, and SHALL take Tackler's own key only as an ephemeral,
sensitive input, so that no key is ever in code, plan or state.

#### Scenario: The stage makes no Grafana key and keeps none
- **WHEN** the code of stage `3-weave` is read
- **THEN** the only objects of Grafana's provider it declares are access policies
- **AND** its input `token_grafana` is declared with `ephemeral = true` and `sensitive = true`
