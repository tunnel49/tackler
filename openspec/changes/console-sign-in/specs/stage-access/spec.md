## MODIFIED Requirements

### Requirement: Only approved runs act as a read-write identity, sign with an App's key or read a Gandi token
Only an approved run SHALL be able to act as a read-write identity, read the key ring beyond the
list of its keys (a key's versions, import jobs), sign with an App's key (the read-only App's
included) or read `gandi-read` or `gandi-write`. A run is approved only when it is the
approver's own first attempt of a manual run, on main, of the workflow named after its
environment.

#### Scenario: Approved Apply runs act as every read-write identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `apply` environment may act as `tackler-bootstrap-rw`, `tackler-resman-rw` and `tackler-workloads-rw`, and as no read-only identity

#### Scenario: Approved Apply runs sign with every App's key and read both Gandi tokens
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `apply` environment may list the key ring, sign with the keys of `readonly`, `repos`, `labels` and `planning`, and read `gandi-read` and `gandi-write`

#### Scenario: Approved app-import runs import App keys and never touch a state key
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `app-import` environment may list the key ring, use import jobs on it, add versions to the four App keys, and see and add versions to the secret `console-github-client-secret`
- **AND** no planned grant names them on a state key, another secret or an identity, and none lets them read a secret's value

#### Scenario: A run counts as approved only when the approver started its first attempt
- **WHEN** stage 0 is planned with the test inputs and an approver ID in the configuration
- **THEN** the identity provider marks a run approved for its environment only when the run was started by hand by that approver, is its first attempt, runs on `refs/heads/main` the workflow named after its environment, and is not a reusable workflow it calls
- **AND** marks every other run `none`

#### Scenario: Only this repository's main branch is trusted
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the identity provider accepts only tokens of the test repository with the test repository and owner IDs on `refs/heads/main`

## ADDED Requirements

### Requirement: The console's identity reads only the client secret
`tackler-console` SHALL hold exactly one grant: reading the versions of
`console-github-client-secret`. No other identity SHALL read that secret's value.

#### Scenario: The console reads its secret and nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-console` holds `roles/secretmanager.secretAccessor` on `console-github-client-secret` and no other planned grant names it
- **AND** no other planned grant gives `roles/secretmanager.secretAccessor` on that secret

### Requirement: Anyone may call the console
The Cloud Run service `console` SHALL be callable by anyone (`allUsers` holds the invoker role on
it, one grant), since the console checks who signs in itself.

#### Scenario: The console is public
- **WHEN** stage 0 is planned with the test inputs and a console image
- **THEN** `allUsers` holds `roles/run.invoker` on the service `console`, through a grant of one member

### Requirement: Stage 0's read-write identity can deploy the console
`config/gcp/org.yaml` SHALL give `tackler-bootstrap-rw` on the seed project the roles to manage
Cloud Run services and Artifact Registry repositories, and stage 0 SHALL let it act as
`tackler-console` only (no other identity), so it can deploy the service as that identity.

#### Scenario: The bootstrap read-write identity can deploy the console
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** `tackler-bootstrap-rw` holds `roles/run.admin` and `roles/artifactregistry.admin` on the seed project, and `roles/iam.serviceAccountUser` on `tackler-console`
- **AND** no planned grant gives a read-only identity or the `plan` environment any role on the console's service, repository, secret or identity
