## MODIFIED Requirements

### Requirement: Apply uses only the stage's read-write access
The command SHALL read the stage's state and make, read and apply plans with only the read-write
access of the `-rw` account its state place names (spec `state-move`), obtained by the command
from the job's Google Cloud sign-in, and SHALL pass OpenTofu no other Google credential, and no
GitHub credential but the module credentials stage `2-github` gets. When that access
can't be obtained it SHALL stop before reading the state.

#### Scenario: The stage is applied with its read-write access
- **WHEN** a valid apply is made
- **THEN** the state of stage `2-project-factory` is read, and every OpenTofu step is taken, with only the read-write access of `tackler-project-factory-rw@example-seed.iam.gserviceaccount.com`
- **AND** no read-only account's access and no other stage's access is obtained

#### Scenario: The job's own credentials don't reach OpenTofu during Apply
- **WHEN** a valid apply is made with `GOOGLE_APPLICATION_CREDENTIALS=/tmp/job-creds.json`, `GOOGLE_OAUTH_ACCESS_TOKEN=ya29.ambient`, `ACTIONS_ID_TOKEN_REQUEST_URL=https://token.example/request`, `ACTIONS_ID_TOKEN_REQUEST_TOKEN=example-request-token`, `GITHUB_TOKEN=ghs_ambient`, `TF_VAR_token_repos=ghs_example` and `GANDI_PERSONAL_ACCESS_TOKEN=example-pat` in its environment
- **THEN** the stage is applied
- **AND** none of `job-creds.json`, `ya29.ambient`, `token.example`, `example-request-token`, `ghs_ambient`, `ghs_example` and `example-pat` reaches OpenTofu, which gets `none` as the token of each of the modules `repos`, `labels` and `planning`

#### Scenario: The read-write token is masked and not shown
- **WHEN** a valid apply is made
- **THEN** stdout holds the line `::add-mask::ya29.token-rw`, written before OpenTofu is first run
- **AND** `ya29.token-rw` appears nowhere else in stdout or stderr, nowhere in `GITHUB_STEP_SUMMARY`, and in no argument of any `gcloud` or `tofu` call

#### Scenario: Only the approver's own first run can act as the stage
- **WHEN** a valid apply is made but the read-write access of `tackler-project-factory-rw@example-seed.iam.gserviceaccount.com` is refused, or obtaining it gives no credential
- **THEN** it stops with a message that contains `can't act as tackler-project-factory-rw@example-seed.iam.gserviceaccount.com` and `only the approver's own first attempt of Setup · Apply`
- **AND** the stage's state is not read and it calls no `tofu`

#### Scenario: Stage 2 is applied with its read-write access
- **WHEN** a valid stage 2 apply is made
- **THEN** the state of stage `2-github` is read, and every OpenTofu step is taken, with only the read-write access of `tackler-github-rw@example-seed.iam.gserviceaccount.com` as Google credential
