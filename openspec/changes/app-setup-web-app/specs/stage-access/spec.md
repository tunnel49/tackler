## MODIFIED Requirements

### Requirement: Only approved runs act as a read-write identity, sign with an App's key or read a Gandi token
Only an approved run SHALL be able to act as a read-write identity, use the key ring beyond the
list of its keys and their versions (import jobs, adding a version), sign with an App's key (the
read-only App's included), add a version to the console's GitHub client secret, or read `gandi-read`
or `gandi-write`. A run is approved only when it is the approver's own first attempt of a manual
run, on main, of the workflow named after its environment.

#### Scenario: Approved Apply runs act as every read-write identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `apply` environment may act as `tackler-bootstrap-rw`, `tackler-resman-rw` and `tackler-workloads-rw`, and as no read-only identity

#### Scenario: Approved Apply runs sign with every App's key and read both Gandi tokens
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `apply` environment may list the key ring, sign with the keys of `readonly`, `repos`, `labels` and `planning`, and read `gandi-read` and `gandi-write`

#### Scenario: Approved app-import runs import App keys and never touch a state key
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `app-import` environment may list the key ring, use import jobs on it, add versions to the four App keys, and list and add versions to the secret `console-github-client-secret`
- **AND** no planned grant names them on a state key, another secret, the value of any secret version, or an identity

#### Scenario: A run counts as approved only when the approver started its first attempt
- **WHEN** stage 0 is planned with the test inputs and an approver ID in the configuration
- **THEN** the identity provider marks a run approved for its environment only when the run was started by hand by that approver, is its first attempt, runs on `refs/heads/main` the workflow named after its environment, and is not a reusable workflow it calls
- **AND** marks every other run `none`

#### Scenario: Only this repository's main branch is trusted
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the identity provider accepts only tokens of the test repository with the test repository and owner IDs on `refs/heads/main`

## ADDED Requirements

### Requirement: The console service reads only GitHub's client secret
The console service's identity `tackler-console` SHALL be able to read the value of the secret
`console-github-client-secret` and nothing else: no key, no state, no other secret, no identity.

#### Scenario: The console's identity holds one grant
- **WHEN** stage 0 is planned with the test inputs
- **THEN** exactly one planned grant names `tackler-console`: `roles/secretmanager.secretAccessor` on `console-github-client-secret`

### Requirement: The console's readers see states, never material
The group `config/gcp/org.yaml` names as the console's readers SHALL be able to list the key
ring's keys and their versions' states, and the versions' states of `console-github-client-secret`,
and SHALL gain nothing else through stage 0's console objects: no key use, no key material, no
secret value. Only a group SHALL be named.

#### Scenario: The readers' group lists keys and versions
- **WHEN** stage 0 is planned with the test inputs and a configuration naming `gcp-organization-admins@example.com` as the console's readers
- **THEN** that group holds `tacklerKeyLister` on the key ring and `roles/secretmanager.viewer` on `console-github-client-secret`, and no other planned grant of stage 0's console objects or the key ring names it

#### Scenario: Readers that aren't a group are refused
- **WHEN** stage 0 is planned with a configuration naming `user:someone@example.com` as the console's readers
- **THEN** the plan fails naming the entry and saying the readers must be a group, and nothing is planned
