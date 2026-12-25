## MODIFIED Requirements

### Requirement: Loom's project holds Loom's secrets
The repository's configuration SHALL give project `loom` of unit `weave` exactly three secrets, all kept in `europe-north1`: `temporal-api-key` and `grafana-write-key`, whose values only `tunnel49/loom`'s GitHub environment `build` may read, and `claude-token`, whose value only its environment `act` may read. The organization's admin group SHALL be able to see them and add versions to them, and SHALL get no role on them that reads a value.

#### Scenario: Each of Loom's secrets, for its one environment
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/gcp/project-factory/`
- **THEN** `t49-weave-loom` gets exactly the secrets `temporal-api-key`, `claude-token` and `grafana-write-key`, each kept in `europe-north1` only
- **AND** `roles/secretmanager.secretAccessor` is granted exactly three times: on `temporal-api-key` and on `grafana-write-key` to the pool's principals for `tunnel49/loom:build`, and on `claude-token` to those for `tunnel49/loom:act`
- **AND** the only other grants on the three are `roles/secretmanager.viewer` and `roles/secretmanager.secretVersionAdder` to `group:gcp-organization-admins@tunnel49.net`, on each
- **AND** the project turns on `secretmanager.googleapis.com`
