# stage-access Specification

## Purpose

Who may do what in Google Cloud, as stage `0-bootstrap` grants it: each stage's read-only and
read-write identity, runs in the `plan` environment, approved runs, and the configuration that
must not widen a read-only identity.

## Requirements

### Requirement: A read-only identity reaches only its own stage's state and lists the bucket
Each stage's read-only identity `tackler-<name>-ro` SHALL be able to read its own stage's state
object, list the state bucket's object names (OpenTofu's init lists them), use its own stage's
state key (decrypt the state, encrypt the saved plan) and read the values handed on to its
stage, and nothing else: no role on any project, folder, the organization or the billing
account, no bucket settings, no other stage's state or key, and no create, replace or delete.

#### Scenario: A read-only identity reads its own state with its own key
- **WHEN** stage 0 is planned with the test inputs
- **THEN** for each stage `0-bootstrap`, `1-resman` and `2-workloads`, its read-only identity may read the objects under the stage's own prefix in the state bucket and may encrypt and decrypt with that stage's state key
- **AND** with no other state key

#### Scenario: A read-only identity holds no role on a project, folder, the organization or billing
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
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

### Requirement: Only stage 2's read-only identity reads the values stage 1 hands on
The read-only identity of the last stage, `tackler-workloads-ro`, SHALL be able to read the
values stage 1 hands on in the bucket (`outputs/`); no other read-only identity SHALL, and
`tackler-resman-ro` SHALL read under `outputs/` only what stage 0 hands on.

#### Scenario: Stage 2's read-only identity reads the handed-on values
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-workloads-ro` may read the objects under `outputs/` in the state bucket

#### Scenario: Earlier read-only identities don't read the handed-on values
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-bootstrap-ro` may read no object under `outputs/`
- **AND** every planned grant of the state bucket to `tackler-resman-ro` that reaches `outputs/` is limited to the object `outputs/0-bootstrap.json`, so it may read no other object under `outputs/`

### Requirement: The plan environment can act as the read-only identities and list the keys
A run in this repository's `plan` environment SHALL be able to act as each of the three
read-only identities and list the keys of the key ring (their names and labels), and SHALL hold
no other access in Google Cloud: no read-write identity, nothing else on the key ring, no use of
any key, no signing with any App's key, no secret.

#### Scenario: The plan environment acts as each read-only identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository may act as `tackler-bootstrap-ro`, `tackler-resman-ro` and `tackler-workloads-ro`

#### Scenario: The plan environment lists the keys and nothing more
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository holds one grant on the key ring, of the custom role `tacklerKeyLister` in the seed project
- **AND** that role holds exactly one permission, `cloudkms.cryptoKeys.list`

#### Scenario: The plan environment holds nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant other than those three and the key ring's `tacklerKeyLister` grant names the `plan` environment
- **AND** in particular none on a read-write identity, any state or App key (the read-only App's included), `gandi-read` or `gandi-write`, and none of `roles/cloudkms.viewer` on the key ring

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

### Requirement: Read-write identities keep main's access
Each stage's read-write identity SHALL keep the access main gives it: read and write its own
stage's state (lock included) with its own key, stage 2's read of the handed-on values, and the
roles `config/gcp/org.yaml` gives it. Stage 1's read-write identity SHALL write under `outputs/`
only what stage 1 hands on, `outputs/1-resman.json`, and SHALL read what stage 0 hands on.

#### Scenario: A read-write identity reads and writes its own state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each stage's read-write identity may read, write and delete objects under the stage's own prefix and encrypt and decrypt with that stage's state key, and with no other state key

#### Scenario: Stage 1 writes the handed-on values and stage 2 reads them
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-rw` may create and overwrite the object `outputs/1-resman.json` and `tackler-workloads-rw` may read the objects under `outputs/`
- **AND** every planned grant of the state bucket to `tackler-resman-rw` that lets it create, overwrite or delete under `outputs/` is limited to the object `outputs/1-resman.json`, so it can't overwrite `outputs/0-bootstrap.json`

#### Scenario: Stage 1's read-write identity reads what stage 0 hands on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-rw` may read the object `outputs/0-bootstrap.json`, and no other object under `outputs/` but `outputs/1-resman.json`

#### Scenario: Configured roles reach the read-write identities
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `bootstrap-rw` one role on the seed project, one on the organization and one on the billing account, and `resman-rw` one on the `units` folder
- **THEN** exactly those four grants are planned, the first three each on the object the test inputs name and `resman-rw`'s on the `units` folder stage 0 makes

### Requirement: The configuration cannot widen a read-only identity
An entry in `config/gcp/org.yaml` that would give a read-only identity, or an identity that is not
one of the six, a role SHALL be refused when the stage is checked, naming the entry, and nothing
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
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** the plan succeeds

### Requirement: Stage 0 hands on to stage 1 alone
Stage 0's read-write identity `tackler-bootstrap-rw` SHALL be able to write the object stage 0
hands on, `outputs/0-bootstrap.json`, and no other object under `outputs/`. Stage 1's read-only
identity `tackler-resman-ro` SHALL be able to read that object. Each SHALL get it from one grant
of one member, limited by its condition to that object.

#### Scenario: Stage 0's read-write identity writes what stage 0 hands on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-bootstrap-rw` may create and overwrite the object `outputs/0-bootstrap.json` in the state bucket
- **AND** every planned grant of the state bucket to `tackler-bootstrap-rw` that reaches `outputs/` is limited to that object

#### Scenario: Stage 1's read-only identity reads what stage 0 hands on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-ro` may read the object `outputs/0-bootstrap.json` in the state bucket, with `roles/storage.objectViewer` limited by its condition to that object

### Requirement: Stage 0's read-write identity can manage the organization baseline
The repository's `config/gcp/org.yaml` SHALL give `tackler-bootstrap-rw` the roles that making
and changing the organization baseline (spec `organization-baseline`) needs, and no read-only
identity SHALL gain any access through the baseline.

#### Scenario: The bootstrap read-write identity holds the baseline's roles
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** `tackler-bootstrap-rw` holds on the organization `roles/resourcemanager.organizationAdmin`, `roles/resourcemanager.folderAdmin`, `roles/resourcemanager.projectCreator`, `roles/orgpolicy.policyAdmin`, `roles/logging.admin`, `roles/essentialcontacts.admin`, `roles/bigquery.admin` and `roles/serviceusage.serviceUsageAdmin`
- **AND** `roles/billing.admin` on the billing account the inputs name

#### Scenario: No read-only identity gains access through the baseline
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** no planned grant on the organization, the billing account, the folder `foundation` or the logs project names a read-only identity or the `plan` environment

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
