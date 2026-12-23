## MODIFIED Requirements

### Requirement: Each stage is planned with only its own read-only access
On reaching stage `<n>-<name>`, and not before, the run SHALL obtain that stage's read-only access
(the `-ro` account its state place names, spec `state-move`) and SHALL plan the stage,
reading its state included, with that access only. It SHALL NOT change the job's Google Cloud
sign-in or write a credential file, and SHALL NOT pass the job's own credentials to OpenTofu.

#### Scenario: Each stage is planned with only that stage's read-only access
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** stage `0-org-setup`'s state is read and its plan is made with only the read-only access of `tackler-org-setup-ro@example-seed.iam.gserviceaccount.com`
- **AND** stage `2-project-factory`'s state is read and its plan is made with only the read-only access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`

#### Scenario: A later stage's access is not used before that stage is reached
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** stage `2-project-factory`'s read-only access is not obtained before stage `0-org-setup` is planned
- **AND** stage `2-github`'s read-only access is never obtained

#### Scenario: The job's sign-in is left as it was
- **WHEN** any run is made, valid or stopped
- **THEN** the job's Google Cloud sign-in and configuration are unchanged afterwards and the run has written no credential file

#### Scenario: The job's own credentials don't reach OpenTofu
- **WHEN** a valid run is made with the job's sign-in in its environment: a credential file `/tmp/job-creds.json` and the runner's identity token request (`https://token.example/request`, `example-request-token`)
- **THEN** every stage is planned
- **AND** neither `job-creds.json`, `token.example` nor `example-request-token` reaches OpenTofu

#### Scenario: A stage's read-only access can't be obtained
- **WHEN** a valid run is made and stage `0-org-setup` is planned, but the read-only access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com` is refused, or obtaining it gives no credential
- **THEN** it stops with a message that contains `can't act as tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`
- **AND** stage `2-project-factory` is not planned and its state is not read, and stage `2-github` is not used
