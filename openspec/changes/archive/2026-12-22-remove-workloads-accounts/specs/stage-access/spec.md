## MODIFIED Requirements

### Requirement: The plan environment can act as the read-only identities and list the keys
A run in this repository's `plan` environment SHALL be able to act as each read-only
identity (FAST's `iac-*-ro`), and list the keys of the key ring (their names and labels) and their
versions (their states) and the seed project's buckets (their names and labels), and SHALL hold no other access in Google Cloud: no read-write identity,
nothing else on the key ring, no key's material, no use of any key, no signing with any App's
key, no secret.

#### Scenario: The plan environment acts as each read-only identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository may act as `iac-org-ro`, `iac-pf-ro` and `iac-github-ro`

#### Scenario: The plan environment lists the keys and nothing more
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the `plan` environment of the test repository holds one grant on the key ring, of the custom role `tacklerKeyLister` in the seed project
- **AND** that role holds exactly two permissions, `cloudkms.cryptoKeys.list` and `cloudkms.cryptoKeyVersions.list`

#### Scenario: The plan environment holds nothing else
- **WHEN** stage 0 is planned with the test inputs
- **THEN** no planned grant other than those three, the key ring's `tacklerKeyLister` grant and the seed project's `tacklerBucketLister` grant names the `plan` environment
- **AND** in particular none on a read-write identity, any state or App key (the read-only App's included), `gandi-read`, `gandi-write` or `github-app-signin`, and none of `roles/cloudkms.viewer` on the key ring

### Requirement: Only approved runs act as a read-write identity, sign with an App's key or read a Gandi token
Only an approved run SHALL be able to act as a read-write identity, use the key ring beyond the
list of its keys and their versions (import jobs, adding a version), sign with an App's key (the
read-only App's included), read `gandi-read` or `gandi-write`, or add a version to `github-app-signin`. A run is approved only when it is the
approver's own first attempt of a manual run, on main, of the workflow named after its
environment.

#### Scenario: Approved Apply runs act as every read-write identity
- **WHEN** stage 0 is planned with the test inputs
- **THEN** approved runs of the `apply` environment may act as `iac-org-rw`, `iac-pf-rw` and `iac-github-rw`, and as no read-only identity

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

## REMOVED Requirements

### Requirement: A read-only identity reaches only its own stage's state and lists the bucket
**Reason**: Its state scenarios are about `tackler-workloads-ro`'s old state, and the account goes.
**Migration**: "A read-only identity holds no role and changes nothing"; the state places are in "FAST's IaC accounts reach only their state's objects and iac-outputs".

### Requirement: Stage 2's read-write identity deploys the sign-in service
**Reason**: `tackler-workloads-rw` goes; only `iac-github-rw` deploys the service.
**Migration**: "iac-github-rw deploys the sign-in service".

### Requirement: Only stage 2-github's accounts are left of main's
**Reason**: Stage 0 makes none of main's stage accounts any more (spec `stage-code`).
**Migration**: "No one reaches the old state bucket".

## ADDED Requirements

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
