## MODIFIED Requirements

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

### Requirement: Read-write identities keep main's access
Each stage's read-write identity SHALL keep main's access: its own stage's state (lock
included) with its own key, stage 2's read of the handed-on values, and the roles that
`iam_by_principals` in `config/gcp/org-setup/` gives
`$iam_principals:service_accounts/iac-0/tackler-<stage>-rw`, on the object of each file.
Stage 1's read-write identity SHALL write under `outputs/`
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
- **WHEN** stage 0 is planned with the test inputs and a configuration whose seed project, organization and billing account files each give `$iam_principals:service_accounts/iac-0/tackler-bootstrap-rw` one role, and whose `units` folder file gives `$iam_principals:service_accounts/iac-0/tackler-resman-rw` one role
- **THEN** exactly those four grants are planned, the first three each to `tackler-bootstrap-rw` on the object the test inputs name and the fourth to `tackler-resman-rw` on the `units` folder stage 0 makes

### Requirement: The configuration cannot widen a read-only identity
An entry under `iam_by_principals` in the org-setup dataset (`config/gcp/org-setup/`) that would
give a read-only identity, or a service account that is not one of the six identities, a role
SHALL be refused when the stage is checked, naming the entry, and nothing
SHALL be planned.

#### Scenario: A role for a read-only identity is refused
- **WHEN** stage 0 is planned with a configuration whose seed project file gives `$iam_principals:service_accounts/iac-0/tackler-bootstrap-ro` a role
- **THEN** the plan fails with a message that names `tackler-bootstrap-ro` and says read-only identities get no role
- **AND** nothing is planned

#### Scenario: A role for an unknown identity is refused
- **WHEN** stage 0 is planned with a configuration whose organization file gives `$iam_principals:service_accounts/iac-0/tackler-audit-rw` a role
- **THEN** the plan fails with a message that names `tackler-audit-rw`
- **AND** nothing is planned

#### Scenario: The repository's configuration gives no read-only identity a role
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org-setup/`
- **THEN** the plan succeeds

### Requirement: Stage 0's read-write identity can manage the organization baseline
The repository's org-setup dataset (`config/gcp/org-setup/`) SHALL give `tackler-bootstrap-rw` the roles that making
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
The repository's org-setup dataset (`config/gcp/org-setup/`) SHALL give `tackler-bootstrap-rw` the role that making the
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
