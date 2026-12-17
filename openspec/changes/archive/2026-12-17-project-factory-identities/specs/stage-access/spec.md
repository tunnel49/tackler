## MODIFIED Requirements

### Requirement: A read-only identity reaches only its own stage's state and lists the bucket
Each stage's read-only identity `tackler-<name>-ro` SHALL be able to read its own stage's state
object, list the state bucket's object names (OpenTofu's init lists them), use its own stage's
state key (decrypt the state, encrypt the saved plan) and read the values handed on to its
stage, and nothing else: no role on any project, folder, the organization or the billing
account, no bucket settings, no other stage's state or key, and no create, replace or delete.

#### Scenario: A read-only identity reads its own state with its own key
- **WHEN** stage 0 is planned with the test inputs
- **THEN** for each stage `0-bootstrap`, `1-resman`, `2-project-factory` and `2-workloads`, its read-only identity may read the objects under the stage's own prefix in the state bucket and may encrypt and decrypt with that stage's state key
- **AND** with no other state key

#### Scenario: A read-only identity holds no role on a project, folder, the organization or billing
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant on a project, folder, the organization or the billing account names any read-only identity

#### Scenario: A read-only identity can't read the bucket's settings or another stage's state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned grant of the state bucket to a read-only identity is limited to objects under that identity's own stage prefix, or to the values handed on to its stage (for stage 1, the object `outputs/0-bootstrap.json`; for stage 2, the objects under `outputs/`), apart from the listing of object names
- **AND** none of them lets it read the bucket's settings

#### Scenario: A read-only identity lists the state bucket's object names
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each read-only identity's read of its own stage's prefix also applies to the state bucket itself, so it may list the bucket's object names, as a read-write identity may

#### Scenario: A read-only identity can create, replace or delete nothing
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant lets a read-only identity create, overwrite or delete any object in the state bucket, including a first state or a lock object
- **AND** none lets it act as another identity, sign with a key or read a secret

### Requirement: The plan environment can act as the read-only identities and list the keys
A run in this repository's `plan` environment SHALL be able to act as each of the four
read-only identities and list the keys of the key ring (their names and labels) and their
versions (their states), and SHALL hold no other access in Google Cloud: no read-write identity,
nothing else on the key ring, no key's material, no use of any key, no signing with any App's
key, no secret (the sign-in App's secret `github-app-signin` included).

#### Scenario: The plan environment acts as each read-only identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository may act as `tackler-bootstrap-ro`, `tackler-resman-ro`, `tackler-project-factory-ro` and `tackler-workloads-ro`

#### Scenario: The plan environment lists the keys and nothing more
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository holds one grant on the key ring, of the custom role `tacklerKeyLister` in the seed project
- **AND** that role holds exactly two permissions, `cloudkms.cryptoKeys.list` and `cloudkms.cryptoKeyVersions.list`

#### Scenario: The plan environment holds nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant other than those four and the key ring's `tacklerKeyLister` grant names the `plan` environment
- **AND** in particular none on a read-write identity, any state or App key (the read-only App's included), `gandi-read`, `gandi-write` or `github-app-signin`, and none of `roles/cloudkms.viewer` on the key ring

### Requirement: Only approved runs act as a read-write identity, sign with an App's key or read a Gandi token
Only an approved run SHALL be able to act as a read-write identity, use the key ring beyond the
list of its keys and their versions (import jobs, adding a version), sign with an App's key (the
read-only App's included), read `gandi-read` or `gandi-write`, or add a version to `github-app-signin`. A run is approved only when it is the
approver's own first attempt of a manual run, on main, of the workflow named after its
environment.

#### Scenario: Approved Apply runs act as every read-write identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `apply` environment may act as `tackler-bootstrap-rw`, `tackler-resman-rw`, `tackler-project-factory-rw` and `tackler-workloads-rw`, and as no read-only identity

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

### Requirement: The configuration cannot widen a read-only identity
An entry in `config/gcp/org-setup/` that would give a read-only identity, or an identity that is not
one of the eight, a role SHALL be refused when the stage is checked, naming the entry, and nothing
SHALL be planned.

#### Scenario: A role for a read-only identity is refused
- **WHEN** stage 0 is planned with a configuration giving `bootstrap-ro` a role on the seed project
- **THEN** the plan fails with a message that names `bootstrap-ro` and says read-only identities get no role
- **AND** nothing is planned

#### Scenario: A role for an unknown identity is refused
- **WHEN** stage 0 is planned with a configuration giving `audit-rw` a role on the organization
- **THEN** the plan fails with a message that names `audit-rw`
- **AND** nothing is planned

#### Scenario: The repository's configuration gives no read-only identity a role
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** the plan succeeds
