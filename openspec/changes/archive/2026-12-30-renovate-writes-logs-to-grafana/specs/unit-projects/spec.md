## ADDED Requirements

### Requirement: Weave's Renovate log job signs in to read its one secret
The repository's configuration SHALL give project `loom`'s pool `github` exactly two providers: `loom`, and `weave`, which SHALL admit only `tunnel49/weave` (repository ID `1508440092`, owner ID `4225280`) on `main` in the GitHub environment `renovate-log`. Reading `renovate-grafana-key` SHALL be the only right that environment gets.

#### Scenario: Renovate's log job signs in from weave's main only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** `t49-weave-loom` gets exactly the providers `loom` and `weave`
- **AND** the condition of `weave` admits no run but of repository `tunnel49/weave`, repository ID `1508440092`, owner ID `4225280`, on `refs/heads/main`, in the environment `renovate-log`
- **AND** the only grant to `tunnel49/weave:renovate-log`, on any key or secret, is `roles/secretmanager.secretAccessor` on `renovate-grafana-key`

## MODIFIED Requirements

### Requirement: Loom's project holds the sandbox's artifact key
The repository's configuration SHALL give unit `weave` a project `loom` holding one key, `sandbox`/`artifacts`, whose only grant is Cloud KMS encrypt/decrypt to `tunnel49/loom`'s GitHub environments `prepare`, `act` and `finalize`, through the provider `loom`, which admits only `tunnel49/loom` (repository ID `1489577150`, owner ID `4225280`) on `main`.

#### Scenario: The sandbox's key, for Loom's main environments only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** `t49-weave-loom` gets exactly one key, labelled `tackler-role=sandbox-artifacts`, and exactly three grants on it, all `roles/cloudkms.cryptoKeyEncrypterDecrypter`, to the pool's principals for `tunnel49/loom:prepare`, `tunnel49/loom:act` and `tunnel49/loom:finalize`
- **AND** its provider `loom` admits no run but of repository `tunnel49/loom`, repository ID `1489577150`, owner ID `4225280`, on `refs/heads/main`

### Requirement: Loom's project holds Loom's secrets
The repository's configuration SHALL give project `loom` of unit `weave` exactly four secrets in `europe-north1`: `temporal-api-key` and `grafana-write-key`, whose values only `tunnel49/loom`'s GitHub environment `build` may read, `claude-token` (only its `act`) and `renovate-grafana-key` (only `tunnel49/weave`'s `renovate-log`). The organization's admin group SHALL see them and add versions, and SHALL get no role that reads a value.

#### Scenario: Each of Loom's secrets, for its one environment
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** `t49-weave-loom` gets exactly the secrets `temporal-api-key`, `claude-token`, `grafana-write-key` and `renovate-grafana-key`, each kept in `europe-north1` only
- **AND** `roles/secretmanager.secretAccessor` is granted exactly four times: on `temporal-api-key` and on `grafana-write-key` to the pool's principals for `tunnel49/loom:build`, on `claude-token` to those for `tunnel49/loom:act`, and on `renovate-grafana-key` to those for `tunnel49/weave:renovate-log`
- **AND** the only other grants on the four are `roles/secretmanager.viewer` and `roles/secretmanager.secretVersionAdder` to `group:gcp-organization-admins@tunnel49.net`, on each
- **AND** the project turns on `secretmanager.googleapis.com`

### Requirement: The sandbox's jobs sign in only from a flow's run or a push
The repository's configuration SHALL let `tunnel49/loom`'s GitHub environments `prepare`, `act` and `finalize` sign in to Google Cloud only in the first attempt of a run that a workflow started with its own token (event `workflow_dispatch`, actor `github-actions[bot]`, ID `41898282`), or in any attempt of a run that a push started. For every other environment it SHALL not matter who started the run, or how.

#### Scenario: The sandbox's jobs, by who started the run
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** the condition of `t49-weave-loom`'s provider `loom` admits environments `prepare`, `act` and `finalize` only when the event is `push`, or when it is `workflow_dispatch`, the actor's ID is `41898282` and the attempt is `1`
- **AND** it asks nothing about the event, the actor or the attempt for any other environment
