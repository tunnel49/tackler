## MODIFIED Requirements

### Requirement: A description that can't be used stops Plan first
Plan SHALL stop before it calls any program when a file in `config/keys/` has no title, no steps, no secret given as `projects/<project>/secrets/<name>`, a lifetime that isn't a positive number of days, or a stage that doesn't exist, naming the file and what is wrong.

#### Scenario: A description without a secret
- **WHEN** a Plan run is made with a file in `config/keys/` that gives no secret
- **THEN** the run stops, naming the file and `secret`, and no program was called

#### Scenario: The repository's own descriptions
- **WHEN** the files in the repository's `config/keys/` are read
- **THEN** there is one for each of `temporal-admin-key`, `grafana-admin-key` and `claude-thread-key`, each needed by `3-weave`, and all can be used
