# stage-access Specification

## Purpose

Who may do what in Google Cloud, as stage `0-org-setup` grants it: each stage's read-only and
read-write identity, runs in the `plan` environment, approved runs, and the configuration that
must not widen a read-only identity.

## Requirements

### Requirement: The plan environment can act as the read-only identities and list the keys
A run in this repository's `plan` environment SHALL be able to act as each read-only
identity (FAST's `iac-*-ro`), and list the keys of the key ring (names and labels), their
versions (states), the seed project's buckets (names and labels), and the versions of
the secrets for Tackler's own keys. It SHALL hold no other access in Google Cloud: no read-write identity,
nothing else on the key ring, no key's material or use, no signing with any App's
key, no secret's value.

#### Scenario: The plan environment acts as each read-only identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository may act as `iac-org-ro`, `iac-pf-ro`, `iac-github-ro` and `iac-weave-ro`

#### Scenario: The plan environment lists the keys and nothing more
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository holds one grant on the key ring, of the custom role `tacklerKeyLister` in the seed project
- **AND** that role holds exactly two permissions, `cloudkms.cryptoKeys.list` and `cloudkms.cryptoKeyVersions.list`

#### Scenario: The plan environment holds nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant other than those four, the key ring's `tacklerKeyLister` grant, the seed project's `tacklerBucketLister` grant, and `roles/secretmanager.viewer` on `temporal-admin-key`, on `grafana-admin-key` and on `claude-thread-key` names the `plan` environment
- **AND** in particular none on a read-write identity, any state or App key (the read-only App's included), `gandi-read`, `gandi-write` or `github-app-signin`, and none of `roles/cloudkms.viewer` on the key ring

### Requirement: Only approved runs act as a read-write identity, sign with an App's key or read a Gandi token
Only an approved run SHALL be able to act as a read-write identity, use the key ring beyond the
list of its keys and their versions (import jobs, adding a version), sign with an App's key (the
read-only App's included), read `gandi-read` or `gandi-write`, or add a version to `github-app-signin`. A run is approved only when it is the
approver's own first attempt of a manual run, on main, of the workflow named after its
environment.

#### Scenario: Approved Apply runs act as every read-write identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `apply` environment may act as `iac-org-rw`, `iac-pf-rw`, `iac-github-rw` and `iac-weave-rw`, and as no read-only identity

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
- **THEN** for every environment but `plan`, and for a run in none, the identity provider accepts only tokens of the test repository with the test repository and owner IDs on `refs/heads/main`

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
`2-github`'s, `iac-weave-*` `3-weave`'s). Beyond its state places, a read-only IaC account SHALL hold no grant, and a
read-write one only its stages' configured roles and the grants named in the scenarios below.

#### Scenario: A FAST account uses its stage's key and no other
- **WHEN** stage 0 is planned with the test inputs
- **THEN** each of `iac-org-ro` and `iac-org-rw` may encrypt and decrypt with stage `0-org-setup`'s state key, each of `iac-pf-ro` and `iac-pf-rw` with `2-project-factory`'s, each of `iac-github-ro` and `iac-github-rw` with `2-github`'s, and each of `iac-weave-ro` and `iac-weave-rw` with `3-weave`'s
- **AND** no planned grant names any of them on another key

#### Scenario: A FAST account holds nothing else
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant names any of the eight accounts other than its state key grant, the grant that lets the `plan` environment or approved Apply runs act as it, its grants on FAST's state buckets or a managed folder in them, for `iac-org-rw`, `iac-pf-rw` and `iac-github-rw` the grants of their stages' configured roles, and for `iac-org-rw` its update of the seed and logs projects and its read of the logs project's roles, and for `iac-github-rw` its deploy grants for the sign-in service (its push to the repository `tackler`, its use of `tackler-web`, `tacklerRunDeployer` and `tacklerRunLister`)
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
managed folders `2-project-factory/`, `2-github/` and `3-weave/` in `iac-stage-state` for the others. Stage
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

#### Scenario: The stage 3-weave's accounts reach their managed folder's objects
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the managed folder `3-weave/` of `iac-stage-state`, `iac-weave-rw` holds `roles/storage.objectUser` and `iac-weave-ro` `roles/storage.objectViewer`, and no one else holds a grant

#### Scenario: Stage 0 writes iac-outputs and the project factory reads it
- **WHEN** stage 0 is planned with the test inputs
- **THEN** on the bucket `iac-outputs`, `iac-org-rw` holds `roles/storage.objectUser`, and `iac-org-ro`, `iac-pf-ro` and `iac-pf-rw` hold `roles/storage.objectViewer`, and no one else holds a grant

#### Scenario: No IaC account manages a state place
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant gives any of FAST's IaC accounts a role other than `roles/storage.objectUser` or `roles/storage.objectViewer` on FAST's buckets or the managed folders, and no planned grant has a condition there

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

### Requirement: A read-only identity holds no role and changes nothing
A read-only identity (FAST's `iac-*-ro`) SHALL hold no role on any project, folder, the
organization or the billing account, and SHALL be able to create, replace or delete nothing.

#### Scenario: A read-only identity holds no role on a project, folder, the organization or billing
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** no planned grant on a project, folder, the organization or the billing account names any read-only identity

#### Scenario: A read-only identity can create, replace or delete nothing
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant lets a read-only identity create, overwrite or delete any object in a state place, including a first state or a lock object
- **AND** none lets it act as another identity, sign with a key or read a secret

### Requirement: iac-github-rw deploys the sign-in service
Stage 2's read-write identity, FAST's `iac-github-rw`, SHALL be
able to push images to the repository `tackler`, act as `tackler-web`, and deploy the Cloud Run service `tackler` in the seed project, with no
predefined Cloud Run role: through the custom roles `tacklerRunDeployer` (the existing service)
and `tacklerRunLister` (listing, operations, and the create with its invoker setting), both
granted on the seed project without a condition.

#### Scenario: iac-github-rw pushes to the repository
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `iac-github-rw` holds `roles/artifactregistry.writer` on the repository `tackler`

#### Scenario: iac-github-rw acts as the service's account
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `iac-github-rw` holds `roles/iam.serviceAccountUser` on the account `tackler-web`, and no other identity holds a role on that account

#### Scenario: iac-github-rw manages Cloud Run
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** `iac-github-rw` holds the custom role `tacklerRunDeployer` of the seed project the inputs name, on that project, and the custom role `tacklerRunLister` of that project, on that project
- **AND** `tacklerRunDeployer` holds exactly `run.services.get`, `run.services.update`, `run.services.delete`, `run.services.getIamPolicy`, `run.revisions.get`, `run.revisions.list`, `run.configurations.get`, `run.configurations.list`, `run.routes.get` and `run.routes.list`
- **AND** `tacklerRunLister` holds exactly `run.services.list`, `run.services.create`, `run.services.setIamPolicy`, `run.operations.get`, `run.operations.list` and `run.locations.list`
- **AND** no planned grant gives it a predefined Cloud Run role (`roles/run.*`)

#### Scenario: The Cloud Run roles are granted without a condition
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no grant of `tacklerRunDeployer` or `tacklerRunLister` to `iac-github-rw` has a condition

### Requirement: No one reaches the old state bucket
Stage 0 SHALL grant no one anything on the old state bucket.

#### Scenario: No planned grant is on the old state bucket
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant is on the state bucket the inputs name

### Requirement: The plan environment signs in from any branch
A run in this repository's `plan` environment SHALL be able to sign in to Google Cloud from any
branch of the repository, so a pull request's files can be planned before they are merged. A run
on anything else than a branch (a tag, a pull request's merge ref) SHALL be refused.

#### Scenario: A branch's run is accepted in the plan environment only
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the identity provider accepts a token of the test repository, with the test repository and owner IDs, on another ref than `refs/heads/main` only when its environment is `plan` and its ref starts with `refs/heads/`

### Requirement: The account of 3-weave adds keys to the units' secrets and reads none
`iac-weave-rw` SHALL be able to add a version to the secrets in the projects under the folder `units`, and SHALL get no role that reads a value, there or elsewhere.

#### Scenario: The account of 3-weave may add secret versions and read none
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** the only grant to `iac-weave-rw` on a folder, project, secret or the organization is `roles/secretmanager.secretVersionAdder` on the folder `units`

### Requirement: Only approved Apply runs read Tackler's own keys
Approved runs of the `apply` environment SHALL be the only ones that can read `temporal-admin-key`, `grafana-admin-key` and `claude-thread-key`.
The organization's admin group SHALL be able to see them and add versions to them, and SHALL get no role on
them that reads a value. Runs of the `plan` environment SHALL be able to see their versions, never a value.

#### Scenario: Who reaches the secrets of Tackler's own keys
- **WHEN** stage 0 is planned with the test inputs and the repository's configuration
- **THEN** exactly five grants are planned on each of `temporal-admin-key`, `grafana-admin-key` and `claude-thread-key`: `roles/secretmanager.secretAccessor` to approved `apply` runs, `roles/secretmanager.viewer` to them and to runs of the `plan` environment, and `roles/secretmanager.viewer` and `roles/secretmanager.secretVersionAdder` to `gcp-organization-admins@tunnel49.net`
