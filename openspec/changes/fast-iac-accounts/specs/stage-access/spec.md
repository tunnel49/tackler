## MODIFIED Requirements

### Requirement: The plan environment can act as the read-only identities and list the keys
A run in this repository's `plan` environment SHALL be able to act as each read-only
identity, the `tackler-*` ones and FAST's `iac-*` ones, and list the keys of the key ring (their names and labels) and their
versions (their states), and SHALL hold no other access in Google Cloud: no read-write identity,
nothing else on the key ring, no key's material, no use of any key, no signing with any App's
key, no secret (the sign-in App's secret `github-app-signin` included).

#### Scenario: The plan environment acts as each read-only identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository may act as `tackler-bootstrap-ro`, `tackler-resman-ro`, `tackler-project-factory-ro`, `tackler-workloads-ro`, `iac-org-ro`, `iac-pf-ro` and `iac-github-ro`

#### Scenario: The plan environment lists the keys and nothing more
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository holds one grant on the key ring, of the custom role `tacklerKeyLister` in the seed project
- **AND** that role holds exactly two permissions, `cloudkms.cryptoKeys.list` and `cloudkms.cryptoKeyVersions.list`

#### Scenario: The plan environment holds nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant other than those seven and the key ring's `tacklerKeyLister` grant names the `plan` environment
- **AND** in particular none on a read-write identity, any state or App key (the read-only App's included), `gandi-read`, `gandi-write` or `github-app-signin`, and none of `roles/cloudkms.viewer` on the key ring

### Requirement: Only approved runs act as a read-write identity, sign with an App's key or read a Gandi token
Only an approved run SHALL be able to act as a read-write identity, use the key ring beyond the
list of its keys and their versions (import jobs, adding a version), sign with an App's key (the
read-only App's included), read `gandi-read` or `gandi-write`, or add a version to `github-app-signin`. A run is approved only when it is the
approver's own first attempt of a manual run, on main, of the workflow named after its
environment.

#### Scenario: Approved Apply runs act as every read-write identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `apply` environment may act as `tackler-bootstrap-rw`, `tackler-resman-rw`, `tackler-project-factory-rw`, `tackler-workloads-rw`, `iac-org-rw`, `iac-pf-rw` and `iac-github-rw`, and as no read-only identity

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

## ADDED Requirements

### Requirement: FAST's IaC accounts use only their stage's key
Each of FAST's IaC accounts SHALL be able to encrypt and decrypt with its stage's state key
(`iac-org-*` with stage `0-bootstrap`'s, `iac-pf-*` with `2-project-factory`'s, `iac-github-*`
with `2-workloads`'s) and with no other key. Until its stage moves to it, it SHALL hold no other
grant: no access to any state bucket and no role on a project, folder, the organization or the
billing account.

#### Scenario: A FAST account uses its stage's key and no other
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each of `iac-org-ro` and `iac-org-rw` may encrypt and decrypt with stage `0-bootstrap`'s state key, each of `iac-pf-ro` and `iac-pf-rw` with `2-project-factory`'s, and each of `iac-github-ro` and `iac-github-rw` with `2-workloads`'s
- **AND** no planned grant names any of them on another key

#### Scenario: A FAST account has no state place or role yet
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant names any of the six accounts other than its state key grant and the grant that lets the `plan` environment or approved Apply runs act as it
