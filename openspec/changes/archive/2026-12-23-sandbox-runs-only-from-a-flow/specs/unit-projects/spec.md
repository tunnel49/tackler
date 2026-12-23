## ADDED Requirements

### Requirement: The sandbox's jobs sign in only from a flow's run or a push
The repository's configuration SHALL let `tunnel49/loom`'s GitHub environments `prepare`, `act` and `finalize` sign in to Google Cloud only in the first attempt of a run that a workflow started with its own token (event `workflow_dispatch`, actor `github-actions[bot]`, ID `41898282`), or in any attempt of a run that a push started. For every other environment it SHALL not matter who started the run, or how.

#### Scenario: The sandbox's jobs, by who started the run
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** the condition of `t49-weave-loom`'s one provider admits environments `prepare`, `act` and `finalize` only when the event is `push`, or when it is `workflow_dispatch`, the actor's ID is `41898282` and the attempt is `1`
- **AND** it asks nothing about the event, the actor or the attempt for any other environment

## MODIFIED Requirements

### Requirement: Loom's project holds the sandbox's artifact key
The repository's configuration SHALL give unit `weave` a project `loom` holding one key, `sandbox`/`artifacts`, whose only grant is Cloud KMS encrypt/decrypt to `tunnel49/loom`'s GitHub environments `prepare`, `act` and `finalize`, through a provider that admits only `tunnel49/loom` (repository ID `1489577150`, owner ID `4225280`) on `main`.

#### Scenario: The sandbox's key, for Loom's main environments only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** `t49-weave-loom` gets exactly one key, labelled `tackler-role=sandbox-artifacts`, and exactly three grants on it, all `roles/cloudkms.cryptoKeyEncrypterDecrypter`, to the pool's principals for `tunnel49/loom:prepare`, `tunnel49/loom:act` and `tunnel49/loom:finalize`
- **AND** its one provider admits no run but of repository `tunnel49/loom`, repository ID `1489577150`, owner ID `4225280`, on `refs/heads/main`

