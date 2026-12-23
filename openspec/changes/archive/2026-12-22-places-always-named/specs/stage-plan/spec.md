## MODIFIED Requirements

### Requirement: The plan uses only the stage's read-only access
The command SHALL plan stage `<n>-<name>`, reading its state included, with only the read-only
access of the `-ro` account its state place names (spec `state-move`), obtained by the command
itself from the job's Google Cloud sign-in; the job need not be signed in as that account. When
that access can't be obtained, the command SHALL stop, naming the account, and make no plan.

#### Scenario: A stage is planned with its read-only access
- **WHEN** a valid run is made
- **THEN** the state of stage `2-project-factory` is read and its plan is made with only the read-only access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`

#### Scenario: The read-only access follows the stage
- **WHEN** `stage plan 2-github` is run with valid settings and `tofu/2-github/` exists
- **THEN** its state is read and its plan is made with only the read-only access of `tackler-github-ro@example-seed.iam.gserviceaccount.com`, and no other stage's access is obtained

#### Scenario: The job need not be signed in as the read-only account
- **WHEN** a valid run is made in a job signed in as an identity that may act as `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com` but is not that account, such as the `plan` environment's
- **THEN** the stage is planned and the command exits 0

#### Scenario: The read-only access can't be obtained
- **WHEN** a valid run is made but the read-only access of `tackler-project-factory-ro@example-seed.iam.gserviceaccount.com` is refused, or obtaining it gives no credential
- **THEN** it stops with a message that contains `can't act as tackler-project-factory-ro@example-seed.iam.gserviceaccount.com`
- **AND** the stage's state is not read and it calls no `tofu`
