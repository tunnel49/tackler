## MODIFIED Requirements

### Requirement: Plan shows a key that is about to expire
When the newest enabled version of a described key's secret is within 30 days of the lifetime the description gives, or past it, the run page SHALL show the key as one that is missing, with the date it expires in place of `no value yet`. A key whose description gives no lifetime SHALL never be shown as one that expires.

#### Scenario: A key that expires soon
- **WHEN** a Plan run is made with a described key that lasts 365 days, whose newest enabled version was made 340 days ago
- **THEN** the run page shows the key's title, its steps, and `renew it before` with the date 25 days from now

#### Scenario: A key that doesn't expire
- **WHEN** a Plan run is made with a described key without a lifetime, whose newest enabled version was made 1000 days ago
- **THEN** the run exits 0, and the run page has no section `## Keys to make by hand`

### Requirement: A description that can't be used stops Plan first
Plan SHALL stop before it calls any program when a file in `config/keys/` has no title, no steps, no secret given as `projects/<project>/secrets/<name>`, a lifetime that isn't a positive number of days, or a stage that doesn't exist, naming the file and what is wrong.

#### Scenario: A description without a secret
- **WHEN** a Plan run is made with a file in `config/keys/` that gives no secret
- **THEN** the run stops, naming the file and `secret`, and no program was called

#### Scenario: The repository's own descriptions
- **WHEN** the files in the repository's `config/keys/` are read
- **THEN** there is one for `temporal-admin-key` and one for `grafana-admin-key`, each needed by `3-weave`, and both can be used
