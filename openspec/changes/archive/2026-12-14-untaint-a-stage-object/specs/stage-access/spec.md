## MODIFIED Requirements

### Requirement: Only approved runs act as a read-write identity, sign with an App's key or read a Gandi token
Only an approved run SHALL be able to act as a read-write identity, read the key ring beyond the
list of its keys (a key's versions, import jobs), sign with an App's key (the read-only App's
included), read `gandi-read` or `gandi-write`, or add a version to `github-app-signin`. A run is approved only when it is the
approver's own first attempt of a manual run, on main, of the workflow named after its
environment, or of `untaint.yaml` in `apply`.

#### Scenario: Approved Apply runs act as every read-write identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `apply` environment may act as `tackler-bootstrap-rw`, `tackler-resman-rw` and `tackler-workloads-rw`, and as no read-only identity

#### Scenario: Approved Apply runs sign with every App's key and read both Gandi tokens
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `apply` environment may list the key ring, sign with the keys of `readonly`, `repos`, `labels` and `planning`, and read `gandi-read` and `gandi-write`

#### Scenario: Approved app-import runs import App keys and never touch a state key
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `app-import` environment may list the key ring, use import jobs on it and add versions to the four App keys
- **AND** no planned grant names them on a state key, an identity, or a secret other than `github-app-signin`

#### Scenario: Approved app-import runs add versions to the sign-in secret and read none
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `app-import` environment hold exactly one grant on `github-app-signin`, of `roles/secretmanager.secretVersionAdder`
- **AND** no planned grant on `github-app-signin` names any other member, and none lets anyone read its versions

#### Scenario: A run counts as approved only when the approver started its first attempt
- **WHEN** stage 0 is planned with the test inputs and an approver ID in the configuration
- **THEN** the identity provider marks a run approved for its environment only when the run was started by hand by that approver, is its first attempt, runs on `refs/heads/main` the workflow named after its environment, and is not a reusable workflow it calls
- **AND** marks every other run `none`

#### Scenario: Only this repository's main branch is trusted
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the identity provider accepts only tokens of the test repository with the test repository and owner IDs on `refs/heads/main`

#### Scenario: An approved untaint run counts as an approved Apply run
- **WHEN** stage 0 is planned with the test inputs and an approver ID in the configuration
- **THEN** the identity provider also marks a run approved for `apply` when it runs `.github/workflows/untaint.yaml` on `refs/heads/main` in environment `apply`, under the same checks of the approver, the first attempt and the reusable workflow
- **AND** no other workflow is named in the mapping but the one named after the environment and `untaint.yaml`
