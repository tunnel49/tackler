# stage-access Specification

## Purpose

Who may do what in Google Cloud, as stage `0-org-setup` grants it: each stage's read-only and
read-write identity, runs in the `plan` environment, approved runs, and the configuration that
must not widen a read-only identity.

## Requirements

### Requirement: A read-only identity reaches only its own stage's state and lists the bucket
Main's read-only identity that is left, `tackler-workloads-ro`, SHALL be able to read its own
stage's old state object (under `2-workloads/`, stage `2-github`'s former name), list the old state bucket's object names (OpenTofu's init lists them) and
use its own stage's state key (decrypt the state, encrypt the saved plan), and nothing else: no
role on any project, folder, the organization or the billing account, no bucket settings, no
other stage's state or key, and no create, replace or delete.

#### Scenario: A read-only identity reads its own state with its own key
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-workloads-ro` may read the objects under `2-workloads/` in the state bucket and may encrypt and decrypt with that stage's state key
- **AND** with no other state key

#### Scenario: A read-only identity holds no role on a project, folder, the organization or billing
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant on a project, folder, the organization or the billing account names any read-only identity

#### Scenario: A read-only identity can't read the bucket's settings or another stage's state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned grant of the state bucket to a read-only identity is limited to objects under that identity's own stage prefix, apart from the listing of object names
- **AND** none of them lets it read the bucket's settings

#### Scenario: A read-only identity lists the state bucket's object names
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each read-only identity's read of its own stage's prefix also applies to the state bucket itself, so it may list the bucket's object names, as a read-write identity may

#### Scenario: A read-only identity can create, replace or delete nothing
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant lets a read-only identity create, overwrite or delete any object in the state bucket, including a first state or a lock object
- **AND** none lets it act as another identity, sign with a key or read a secret

### Requirement: The plan environment can act as the read-only identities and list the keys
A run in this repository's `plan` environment SHALL be able to act as each read-only
identity (`tackler-workloads-ro` and FAST's `iac-*-ro`), and list the keys of the key ring (their names and labels) and their
versions (their states) and the seed project's buckets (their names and labels), and SHALL hold no other access in Google Cloud: no read-write identity,
nothing else on the key ring, no key's material, no use of any key, no signing with any App's
key, no secret.

#### Scenario: The plan environment acts as each read-only identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository may act as `tackler-workloads-ro`, `iac-org-ro`, `iac-pf-ro` and `iac-github-ro`

#### Scenario: The plan environment lists the keys and nothing more
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository holds one grant on the key ring, of the custom role `tacklerKeyLister` in the seed project
- **AND** that role holds exactly two permissions, `cloudkms.cryptoKeys.list` and `cloudkms.cryptoKeyVersions.list`

#### Scenario: The plan environment holds nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant other than those four, the key ring's `tacklerKeyLister` grant and the seed project's `tacklerBucketLister` grant names the `plan` environment
- **AND** in particular none on a read-write identity, any state or App key (the read-only App's included), `gandi-read`, `gandi-write` or `github-app-signin`, and none of `roles/cloudkms.viewer` on the key ring

### Requirement: Only approved runs act as a read-write identity, sign with an App's key or read a Gandi token
Only an approved run SHALL be able to act as a read-write identity, use the key ring beyond the
list of its keys and their versions (import jobs, adding a version), sign with an App's key (the
read-only App's included), read `gandi-read` or `gandi-write`, or add a version to `github-app-signin`. A run is approved only when it is the
approver's own first attempt of a manual run, on main, of the workflow named after its
environment.

#### Scenario: Approved Apply runs act as every read-write identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `apply` environment may act as `tackler-workloads-rw`, `iac-org-rw`, `iac-pf-rw` and `iac-github-rw`, and as no read-only identity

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
one of FAST's IaC accounts, a role SHALL be refused when the stage is checked, naming the entry, and nothing
SHALL be planned.

#### Scenario: A role for a read-only identity is refused
- **WHEN** stage 0 is planned with a configuration giving `iac-org-ro` a role on the seed project
- **THEN** the plan fails with a message that names `iac-org-ro` and says read-only identities get no role
- **AND** nothing is planned

#### Scenario: A role for an unknown identity is refused
- **WHEN** stage 0 is planned with a configuration giving `audit-rw` a role on the organization
- **THEN** the plan fails with a message that names `audit-rw`
- **AND** nothing is planned

#### Scenario: The repository's configuration gives no read-only identity a role
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** the plan succeeds

### Requirement: No read-only identity reaches the sign-in service's objects
No read-only identity and no run in the `plan` environment SHALL gain any access to the image
repository, the service's account or the sign-in secret, so Plan can't push an image, deploy, or
read the App's secret.

#### Scenario: Nothing new for Plan
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant on the repository `tackler`, the account `tackler-web`, the secret `github-app-signin` or of a Cloud Run role (`tacklerRunDeployer` included) or Artifact Registry role names a read-only identity or the `plan` environment

### Requirement: Stage 2's read-write identity deploys the sign-in service
Stage 2's read-write identities, `tackler-workloads-rw` and FAST's `iac-github-rw`, SHALL each be
able to push images to the repository `tackler`, act as `tackler-web`, and deploy the Cloud Run service `tackler` in the seed project, with no
predefined Cloud Run role: through the custom roles `tacklerRunDeployer` (the existing service)
and `tacklerRunLister` (listing, operations, and the create with its invoker setting), both
granted on the seed project without a condition.

#### Scenario: The workloads read-write identity pushes to the repository
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-workloads-rw` and `iac-github-rw` each hold `roles/artifactregistry.writer` on the repository `tackler`

#### Scenario: The workloads read-write identity acts as the service's account
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-workloads-rw` and `iac-github-rw` each hold `roles/iam.serviceAccountUser` on the account `tackler-web`, and no other identity holds a role on that account

#### Scenario: The workloads read-write identity manages Cloud Run
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** `tackler-workloads-rw` and `iac-github-rw` each hold the custom role `tacklerRunDeployer` of the seed project the inputs name, on that project, and the custom role `tacklerRunLister` of that project, on that project
- **AND** `tacklerRunDeployer` holds exactly `run.services.get`, `run.services.update`, `run.services.delete`, `run.services.getIamPolicy`, `run.revisions.get`, `run.revisions.list`, `run.configurations.get`, `run.configurations.list`, `run.routes.get` and `run.routes.list`
- **AND** `tacklerRunLister` holds exactly `run.services.list`, `run.services.create`, `run.services.setIamPolicy`, `run.operations.get`, `run.operations.list` and `run.locations.list`
- **AND** no planned grant gives either of them a predefined Cloud Run role (`roles/run.*`)

#### Scenario: The Cloud Run roles are granted without a condition
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no grant of `tacklerRunDeployer` or `tacklerRunLister` to `tackler-workloads-rw` or `iac-github-rw` has a condition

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
`2-github`'s). Beyond its state places, a read-only IaC account SHALL hold no grant, and a
read-write one only its stages' configured roles and the grants named in the scenarios below.

#### Scenario: A FAST account uses its stage's key and no other
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each of `iac-org-ro` and `iac-org-rw` may encrypt and decrypt with stage `0-org-setup`'s state key, each of `iac-pf-ro` and `iac-pf-rw` with `2-project-factory`'s, and each of `iac-github-ro` and `iac-github-rw` with `2-github`'s
- **AND** no planned grant names any of them on another key

#### Scenario: A FAST account holds nothing else
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant names any of the six accounts other than its state key grant, the grant that lets the `plan` environment or approved Apply runs act as it, its grants on FAST's state buckets or a managed folder in them, for `iac-org-rw`, `iac-pf-rw` and `iac-github-rw` the grants of their stages' configured roles, and for `iac-org-rw` its update of the seed and logs projects and its read of the logs project's roles, and for `iac-github-rw` its deploy grants for the sign-in service (its push to the repository `tackler`, its use of `tackler-web`, `tacklerRunDeployer` and `tacklerRunLister`)
- **AND** no grant on the old state bucket names any of them

### Requirement: Plan and Apply runs list the seed project's buckets
The `plan` environment and approved runs of the `apply` environment SHALL be able to list the
seed project's buckets with their names and labels, to find a state place by its label (spec
`state-move`), and SHALL get nothing else of a bucket from it: no object, no setting, no access.

#### Scenario: Plan and Apply runs list the buckets and nothing more
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment and approved runs of the `apply` environment each hold one grant on the seed project of the custom role `tacklerBucketLister` in the seed project, without a condition
- **AND** that role holds exactly one permission, `storage.buckets.list`

### Requirement: Stage 2-project-factory's read-write identity holds a role for everything its code makes
For every resource type in `tofu/2-project-factory/`, the roles `config/gcp/org-setup/` gives `iac-pf-rw` SHALL include the role Google documents for making that type, on the folder `units` (inherited by each unit project) or, for a project's billing link, on the billing account. Being a project's creator SHALL NOT count as holding a role.

#### Scenario: Every resource type of stage 2-project-factory has its role
- **WHEN** the stage's code and the repository's `config/gcp/org-setup/` are read
- **THEN** every resource type the code declares has a role in Tackler's table of the roles making it needs, and `iac-pf-rw` holds each of those roles where the table says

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

### Requirement: Only stage 2-github's accounts are left of main's
Of main's stage accounts, stage 0 SHALL make only `tackler-workloads-ro` and
`tackler-workloads-rw`, which stage `2-github` ran as under its former name, `2-workloads`.
`tackler-workloads-rw` SHALL be able to read and write that stage's old state (lock included)
with that stage's state key. No other
account SHALL reach the old state bucket.

#### Scenario: tackler-workloads-rw reads and writes its own state
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-workloads-rw` may read, write and delete objects under `2-workloads/` in the state bucket the inputs name, and encrypt and decrypt with that stage's state key, and with no other state key

#### Scenario: No other account reaches the old state bucket
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the only grants on the state bucket the inputs name are `roles/storage.objectViewer` to `tackler-workloads-ro` and `roles/storage.objectUser` to `tackler-workloads-rw`
- **AND** each is limited to listing object names and to the objects under `2-workloads/`

### Requirement: The read-write IaC accounts hold their configured roles
Each role `config/gcp/org-setup/` gives `iac-org-rw`, `iac-pf-rw` or `iac-github-rw` under
`stages:` SHALL be granted to that account on the object the file stands for.

#### Scenario: iac-org-rw holds its configured roles
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `iac-org-rw` one role on the seed project, one on the organization, one on the billing account and one on the `units` folder
- **THEN** `iac-org-rw` holds each of those four roles, the first three each on the object the test inputs name and the fourth on the `units` folder stage 0 makes, and no other role on a project, folder, the organization or the billing account

#### Scenario: iac-pf-rw holds its configured roles
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `iac-pf-rw` one role on the `units` folder and one on the billing account
- **THEN** `iac-pf-rw` holds those two roles on the `units` folder stage 0 makes and on the billing account the test inputs name, and no other role on a project, folder, the organization or the billing account

#### Scenario: iac-github-rw holds its configured roles
- **WHEN** stage 0 is planned with the test inputs and a configuration giving `iac-github-rw` one role on the seed project
- **THEN** `iac-github-rw` holds that role on the seed project the test inputs name, and no other role on a project, folder, the organization or the billing account but the sign-in service's `tacklerRunDeployer` and `tacklerRunLister` on the seed project

### Requirement: iac-org-rw can manage the organization baseline
The repository's `config/gcp/org-setup/` SHALL give `iac-org-rw` the roles that making
and changing the organization baseline (spec `organization-baseline`) needs, and no read-only
identity SHALL gain any access through the baseline.

#### Scenario: iac-org-rw holds the baseline's roles
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** `iac-org-rw` holds on the organization `roles/resourcemanager.organizationAdmin`, `roles/resourcemanager.folderAdmin`, `roles/resourcemanager.projectCreator`, `roles/orgpolicy.policyAdmin`, `roles/logging.admin`, `roles/essentialcontacts.admin`, `roles/bigquery.admin` and `roles/serviceusage.serviceUsageAdmin`
- **AND** `roles/billing.admin` on the billing account the inputs name

#### Scenario: No read-only identity gains access through the baseline
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant on the organization, the billing account, the folder `foundation` or the logs project names a read-only identity or the `plan` environment

### Requirement: iac-org-rw can make the image repository
The repository's `config/gcp/org-setup/` SHALL give `iac-org-rw` the role that making the
image repository and granting on it needs, on the seed project.

#### Scenario: iac-org-rw manages Artifact Registry
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** `iac-org-rw` holds `roles/artifactregistry.admin` on the seed project the inputs name

### Requirement: iac-org-rw can update the seed and logs projects
Stage 0 SHALL grant `iac-org-rw`, on the seed project and on the logs project, a custom role of
that project holding only `resourcemanager.projects.update`, so it can change their display names
and labels, and on the logs project `roles/iam.roleViewer`, so it can read that role.

#### Scenario: iac-org-rw may update the seed and logs projects
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `iac-org-rw` holds `projects/t49-seedaa/roles/tacklerProjectUpdater` on the seed project `t49-seedaa`
- **AND** `iac-org-rw` holds the logs project's custom role `tacklerProjectUpdater` on the logs project, and that role holds exactly `resourcemanager.projects.update`

#### Scenario: iac-org-rw reads the logs project's roles
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `iac-org-rw` holds `roles/iam.roleViewer` on the logs project, without a condition
