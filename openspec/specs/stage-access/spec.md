# stage-access Specification

## Purpose

Who may do what in Google Cloud, as stage `0-org-setup` grants it: each stage's read-only and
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
- **THEN** for each stage `0-org-setup` (its identities' prefix still its former name `0-bootstrap/`, until tackler#176), `1-resman`, `2-project-factory` and `2-workloads`, its read-only identity may read the objects under the stage's own prefix in the state bucket and may encrypt and decrypt with that stage's state key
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

### Requirement: Only stage 2's read-only identity reads the values stage 1 hands on
The read-only identities of stage `2-project-factory`, `tackler-project-factory-ro` and FAST's
`iac-pf-ro`, SHALL be able to read the values stage 1 hands on in the bucket (`outputs/`), and
so SHALL the stage's read-write IaC account `iac-pf-rw`; no other read-only
identity SHALL, `tackler-workloads-ro` included, and
`tackler-resman-ro` SHALL read under `outputs/` only what stage 0 hands on.

#### Scenario: Stage 2's read-only identity reads the handed-on values
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-project-factory-ro`, `iac-pf-ro` and `iac-pf-rw` may each read the objects under `outputs/` in the state bucket, and only those
- **AND** no planned grant of the state bucket lets `tackler-workloads-ro` read under `outputs/`

#### Scenario: Earlier read-only identities don't read the handed-on values
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-bootstrap-ro` may read no object under `outputs/`
- **AND** every planned grant of the state bucket to `tackler-resman-ro` that reaches `outputs/` is limited to the object `outputs/0-bootstrap.json`, so it may read no other object under `outputs/`

### Requirement: The plan environment can act as the read-only identities and list the keys
A run in this repository's `plan` environment SHALL be able to act as each read-only
identity (`tackler-*` and `iac-*`), and list the keys of the key ring (their names and labels) and their
versions (their states) and the seed project's buckets (their names and labels), and SHALL hold no other access in Google Cloud: no read-write identity,
nothing else on the key ring, no key's material, no use of any key, no signing with any App's
key, no secret.

#### Scenario: The plan environment acts as each read-only identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository may act as `tackler-bootstrap-ro`, `tackler-resman-ro`, `tackler-project-factory-ro`, `tackler-workloads-ro`, `iac-org-ro`, `iac-pf-ro` and `iac-github-ro`

#### Scenario: The plan environment lists the keys and nothing more
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository holds one grant on the key ring, of the custom role `tacklerKeyLister` in the seed project
- **AND** that role holds exactly two permissions, `cloudkms.cryptoKeys.list` and `cloudkms.cryptoKeyVersions.list`

#### Scenario: The plan environment holds nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant other than those seven, the key ring's `tacklerKeyLister` grant and the seed project's `tacklerBucketLister` grant names the `plan` environment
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

### Requirement: Read-write identities keep main's access
Each stage's read-write identity SHALL keep the access main gives it: read and write its own
stage's state (lock included) with its own key, stage `2-project-factory` reading the handed-on values, and the
roles `config/gcp/org-setup/` gives it. Stage 1's read-write identity SHALL write under `outputs/`
only what stage 1 hands on, `outputs/1-resman.json`, and SHALL read what stage 0 hands on.

#### Scenario: A read-write identity reads and writes its own state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each stage's read-write identity may read, write and delete objects under the stage's own prefix and encrypt and decrypt with that stage's state key, and with no other state key

#### Scenario: Stage 1 writes the handed-on values and stage 2 reads them
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-rw` may create and overwrite the object `outputs/1-resman.json` and `tackler-project-factory-rw` may read the objects under `outputs/`, and no planned grant lets `tackler-workloads-rw` read under `outputs/`
- **AND** every planned grant of the state bucket to `tackler-resman-rw` that lets it create, overwrite or delete under `outputs/` is limited to the object `outputs/1-resman.json`, so it can't overwrite `outputs/0-bootstrap.json`

#### Scenario: Stage 1's read-write identity reads what stage 0 hands on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-rw` may read the object `outputs/0-bootstrap.json`, and no other object under `outputs/` but `outputs/1-resman.json`

#### Scenario: Configured roles reach the read-write identities
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `bootstrap-rw` one role on the seed project, one on the organization and one on the billing account, and `resman-rw` one on the `units` folder
- **THEN** exactly those four grants to `tackler-*` identities are planned, the first three each on the object the test inputs name and `resman-rw`'s on the `units` folder stage 0 makes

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

### Requirement: Stage 0 hands on to stage 1 alone
Stage 0's read-write identities, `tackler-bootstrap-rw` and FAST's `iac-org-rw`, SHALL each be
able to write the object stage 0 hands on, `outputs/0-bootstrap.json`, and no other object
under `outputs/`. Stage 1's read-only identity `tackler-resman-ro` SHALL be able to read that
object. Each SHALL get it from one grant of one member, limited by its condition to that object.

#### Scenario: Stage 0's read-write identity writes what stage 0 hands on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-bootstrap-rw` and `iac-org-rw` may each create and overwrite the object `outputs/0-bootstrap.json` in the state bucket
- **AND** every planned grant of the state bucket to `tackler-bootstrap-rw` or `iac-org-rw` that reaches `outputs/` is limited to that object

#### Scenario: Stage 1's read-only identity reads what stage 0 hands on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-resman-ro` may read the object `outputs/0-bootstrap.json` in the state bucket, with `roles/storage.objectViewer` limited by its condition to that object

### Requirement: Stage 0's read-write identity can manage the organization baseline
The repository's `config/gcp/org-setup/` SHALL give `tackler-bootstrap-rw` the roles that making
and changing the organization baseline (spec `organization-baseline`) needs, and no read-only
identity SHALL gain any access through the baseline.

#### Scenario: The bootstrap read-write identity holds the baseline's roles
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** `tackler-bootstrap-rw` holds on the organization `roles/resourcemanager.organizationAdmin`, `roles/resourcemanager.folderAdmin`, `roles/resourcemanager.projectCreator`, `roles/orgpolicy.policyAdmin`, `roles/logging.admin`, `roles/essentialcontacts.admin`, `roles/bigquery.admin` and `roles/serviceusage.serviceUsageAdmin`
- **AND** `roles/billing.admin` on the billing account the inputs name

#### Scenario: No read-only identity gains access through the baseline
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant on the organization, the billing account, the folder `foundation` or the logs project names a read-only identity or the `plan` environment

### Requirement: Stage 0's read-write identity can make the image repository
The repository's `config/gcp/org-setup/` SHALL give `tackler-bootstrap-rw` the role that making the
image repository and granting on it needs, on the seed project.

#### Scenario: The bootstrap read-write identity manages Artifact Registry
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** `tackler-bootstrap-rw` holds `roles/artifactregistry.admin` on the seed project the inputs name

### Requirement: No read-only identity reaches the sign-in service's objects
No read-only identity and no run in the `plan` environment SHALL gain any access to the image
repository, the service's account or the sign-in secret, so Plan can't push an image, deploy, or
read the App's secret.

#### Scenario: Nothing new for Plan
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant on the repository `tackler`, the account `tackler-web`, the secret `github-app-signin` or of a Cloud Run role (`tacklerRunDeployer` included) or Artifact Registry role names a read-only identity or the `plan` environment

### Requirement: Stage 2's read-write identity deploys the sign-in service
`tackler-workloads-rw` SHALL be able to push images to the repository `tackler`, act as
`tackler-web`, and deploy the Cloud Run service `tackler` in the seed project, with no
predefined Cloud Run role: through the custom roles `tacklerRunDeployer` (the existing service)
and `tacklerRunLister` (listing, operations, and the create with its invoker setting), both
granted on the seed project without a condition.

#### Scenario: The workloads read-write identity pushes to the repository
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-workloads-rw` holds `roles/artifactregistry.writer` on the repository `tackler`

#### Scenario: The workloads read-write identity acts as the service's account
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-workloads-rw` holds `roles/iam.serviceAccountUser` on the account `tackler-web`, and no other identity holds a role on that account

#### Scenario: The workloads read-write identity manages Cloud Run
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** `tackler-workloads-rw` holds the custom role `tacklerRunDeployer` of the seed project the inputs name, on that project, and the custom role `tacklerRunLister` of that project, on that project
- **AND** `tacklerRunDeployer` holds exactly `run.services.get`, `run.services.update`, `run.services.delete`, `run.services.getIamPolicy`, `run.revisions.get`, `run.revisions.list`, `run.configurations.get`, `run.configurations.list`, `run.routes.get` and `run.routes.list`
- **AND** `tacklerRunLister` holds exactly `run.services.list`, `run.services.create`, `run.services.setIamPolicy`, `run.operations.get`, `run.operations.list` and `run.locations.list`
- **AND** no planned grant gives `tackler-workloads-rw` a predefined Cloud Run role (`roles/run.*`)

#### Scenario: The Cloud Run roles are granted without a condition
- **WHEN** stage 0 is planned with the test inputs
- **THEN** neither the grant of `tacklerRunDeployer` nor that of `tacklerRunLister` to `tackler-workloads-rw` has a condition

### Requirement: The sign-in service's account reads the sign-in secret and lists the keys
The sign-in service's account `tackler-web` SHALL be able to read the versions of the sign-in
secret `github-app-signin` and to list the key ring's keys and their versions' states (the role
`tacklerKeyLister` on the key ring), and SHALL hold no other access: no role on a project,
folder, the organization or billing, no other secret, no use of a key, no bucket, and no other
identity.

#### Scenario: The service's account reads the sign-in secret and lists the keys
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-web` holds `roles/secretmanager.secretAccessor` on the secret `github-app-signin` and `projects/t49-seedaa/roles/tacklerKeyLister` on the key ring
- **AND** no other planned grant names `tackler-web`

### Requirement: FAST's IaC accounts hold only their key, state places and stages' roles
Each of FAST's IaC accounts SHALL encrypt and decrypt with its stage's state key only
(`iac-org-*` stage `0-org-setup`'s, `iac-pf-*` `2-project-factory`'s, `iac-github-*`
`2-workloads`'s). Beyond its state places, a read-only IaC account SHALL hold no grant, and a
read-write one only its stages' configured roles and the grants named in the scenarios below.

#### Scenario: A FAST account uses its stage's key and no other
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each of `iac-org-ro` and `iac-org-rw` may encrypt and decrypt with stage `0-org-setup`'s state key, each of `iac-pf-ro` and `iac-pf-rw` with `2-project-factory`'s, and each of `iac-github-ro` and `iac-github-rw` with `2-workloads`'s
- **AND** no planned grant names any of them on another key

#### Scenario: A FAST account holds nothing else
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant names any of the six accounts other than its state key grant, the grant that lets the `plan` environment or approved Apply runs act as it, its grants on FAST's state buckets or a managed folder in them, for `iac-org-rw`, `iac-pf-rw` and `iac-github-rw` the grants of their stages' configured roles, for `iac-pf-ro` and `iac-pf-rw` their read of `outputs/` in the state bucket, and for `iac-org-rw` its update of the seed and logs projects, its read of the logs project's roles and its write of `outputs/0-bootstrap.json`
- **AND** no other grant on the state bucket names any of them

### Requirement: FAST's read-write IaC accounts hold their stages' configured roles
Each role `config/gcp/org-setup/` gives under `stages:` SHALL also be granted, on the same
object, to the read-write IaC account standing for that stage: `iac-org-rw` for `bootstrap-rw`
and `resman-rw`, `iac-pf-rw` for `project-factory-rw`,
`iac-github-rw` for `workloads-rw`.

#### Scenario: iac-org-rw holds stage 0's and stage 1's configured roles
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `bootstrap-rw` one role on the seed project, one on the organization and one on the billing account, and `resman-rw` one on the `units` folder
- **THEN** `iac-org-rw` holds each of those four roles on the same object as the `tackler-*` identity it was configured for, and no other role on a project, folder, the organization or the billing account

#### Scenario: iac-pf-rw holds the project factory's configured roles
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `project-factory-rw` one role on the `units` folder and one on the billing account
- **THEN** `iac-pf-rw` holds those two roles on the `units` folder stage 0 makes and on the billing account the test inputs name, and no other role on a project, folder, the organization or the billing account

#### Scenario: iac-github-rw holds the workloads stage's configured roles
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `workloads-rw` one role on the seed project
- **THEN** `iac-github-rw` holds that role on the seed project the test inputs name, and no other role on a project, folder, the organization or the billing account
- **AND** none of the sign-in service's deploy grants `tackler-workloads-rw` holds beyond its configured roles names `iac-github-rw`

### Requirement: Stage 0's read-write identity can rename the seed project
Stage 0 SHALL grant `tackler-bootstrap-rw` and `iac-org-rw`, on the seed project, a custom role
of the seed project holding only `resourcemanager.projects.update`, so they can change the seed
project's display name and labels. Stage 0 SHALL grant `iac-org-rw`, on the logs project, a
custom role of the logs project holding only `resourcemanager.projects.update`, and
`roles/iam.roleViewer`, so it can read that role (`tackler-bootstrap-rw` owns the logs project
as its creator).

#### Scenario: The bootstrap read-write identity may update the seed project
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-bootstrap-rw` holds `projects/t49-seedaa/roles/tacklerProjectUpdater` on the seed project `t49-seedaa`
- **AND** that role holds exactly `resourcemanager.projects.update`

#### Scenario: iac-org-rw may update the seed and logs projects
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `iac-org-rw` holds `projects/t49-seedaa/roles/tacklerProjectUpdater` on the seed project `t49-seedaa`
- **AND** `iac-org-rw` holds the logs project's custom role `tacklerProjectUpdater` on the logs project, and that role holds exactly `resourcemanager.projects.update`

#### Scenario: iac-org-rw reads the logs project's roles
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `iac-org-rw` holds `roles/iam.roleViewer` on the logs project, without a condition

### Requirement: Plan and Apply runs list the seed project's buckets
The `plan` environment and approved runs of the `apply` environment SHALL be able to list the
seed project's buckets with their names and labels, to find a state place by its label (spec
`state-move`), and SHALL get nothing else of a bucket from it: no object, no setting, no access.

#### Scenario: Plan and Apply runs list the buckets and nothing more
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment and approved runs of the `apply` environment each hold one grant on the seed project of the custom role `tacklerBucketLister` in the seed project, without a condition
- **AND** that role holds exactly one permission, `storage.buckets.list`

### Requirement: Stage 2-project-factory's read-write identity holds a role for everything its code makes
For every resource type in `tofu/2-project-factory/`, the roles `config/gcp/org-setup/` gives `project-factory-rw` SHALL include the role Google documents for making that type, on the folder `units` (inherited by each unit project) or, for a project's billing link, on the billing account. Being a project's creator SHALL NOT count as holding a role.

#### Scenario: Every resource type of stage 2-project-factory has its role
- **WHEN** the stage's code and the repository's `config/gcp/org-setup/` are read
- **THEN** every resource type the code declares has a role in Tackler's table of the roles making it needs, and `project-factory-rw` holds each of those roles where the table says

#### Scenario: A resource type without a known role
- **WHEN** the stage's code declares a resource type the table doesn't list
- **THEN** the check fails, naming the type

### Requirement: FAST's IaC accounts reach only their state's objects and iac-outputs
A stage's read-write IaC account SHALL hold `roles/storage.objectUser` on its stage's state
place and its read-only account `roles/storage.objectViewer`: `iac-org-state` for stage 0, the
managed folders `2-project-factory/` and `2-github/` in `iac-stage-state` for the others. Stage
0's IaC accounts SHALL hold the same on `iac-outputs`, which the project factory's accounts
SHALL read. No other identity SHALL hold a grant there.

#### Scenario: Stage 0's accounts reach iac-org-state's objects
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the bucket `iac-org-state`, `iac-org-rw` holds `roles/storage.objectUser` and `iac-org-ro` `roles/storage.objectViewer`, and no one else holds a grant

#### Scenario: The project factory's accounts reach their managed folder's objects
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the managed folder `2-project-factory/` of `iac-stage-state`, `iac-pf-rw` holds `roles/storage.objectUser` and `iac-pf-ro` `roles/storage.objectViewer`, and no one else holds a grant
- **AND** no planned grant is on the bucket `iac-stage-state` itself

#### Scenario: The GitHub stage's accounts reach their managed folder's objects
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the managed folder `2-github/` of `iac-stage-state`, `iac-github-rw` holds `roles/storage.objectUser` and `iac-github-ro` `roles/storage.objectViewer`, and no one else holds a grant

#### Scenario: Stage 0 writes iac-outputs and the project factory reads it
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the bucket `iac-outputs`, `iac-org-rw` holds `roles/storage.objectUser`, and `iac-org-ro`, `iac-pf-ro` and `iac-pf-rw` hold `roles/storage.objectViewer`, and no one else holds a grant

#### Scenario: No IaC account manages a state place
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant gives any of FAST's IaC accounts a role other than `roles/storage.objectUser` or `roles/storage.objectViewer` on FAST's buckets or the managed folders, and no planned grant has a condition there
