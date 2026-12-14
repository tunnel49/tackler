# Spec Delta

## ADDED Requirements

### Requirement: The sign-in service's account reads only the sign-in secret
The sign-in service's account `tackler-web` SHALL be able to read the versions of the sign-in
secret `github-app-signin` (change `signin-app-secret`) and SHALL hold no other access: no role on
a project, folder, the organization or billing, no other secret, key or bucket, and no other
identity.

#### Scenario: The service's account reads the sign-in secret
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-web` holds `roles/secretmanager.secretAccessor` on the secret `github-app-signin`
- **AND** no other planned grant names `tackler-web`

### Requirement: Stage 2's read-write identity can deploy the sign-in service
`tackler-workloads-rw` SHALL be able to push images to the repository `tackler`, act as
`tackler-web`, and manage Cloud Run services in the seed project, each from one grant of one
member. The last SHALL be a custom role stage 0 makes in the seed project, holding only what
creating, reading, updating and deleting a Cloud Run service with its invoker check off needs,
and no predefined Cloud Run role.

#### Scenario: The workloads read-write identity pushes to the repository
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-workloads-rw` holds `roles/artifactregistry.writer` on the repository `tackler`

#### Scenario: The workloads read-write identity acts as the service's account
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-workloads-rw` holds `roles/iam.serviceAccountUser` on the account `tackler-web`, and no other identity holds a role on that account

#### Scenario: The workloads read-write identity manages Cloud Run
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** `tackler-workloads-rw` holds the custom role `tacklerRunDeployer` of the seed project the inputs name, on that project
- **AND** that role holds exactly `run.services.create`, `run.services.get`, `run.services.list`, `run.services.update`, `run.services.delete`, `run.services.getIamPolicy`, `run.services.setIamPolicy`, `run.operations.get`, `run.operations.list`, `run.revisions.get`, `run.revisions.list`, `run.configurations.get`, `run.configurations.list`, `run.routes.get`, `run.routes.list` and `run.locations.list`
- **AND** no planned grant gives `tackler-workloads-rw` a predefined Cloud Run role (`roles/run.*`)

### Requirement: Stage 0's read-write identity can make the image repository
The repository's `config/gcp/org.yaml` SHALL give `tackler-bootstrap-rw` the role that making the
image repository and granting on it needs, on the seed project.

#### Scenario: The bootstrap read-write identity manages Artifact Registry
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** `tackler-bootstrap-rw` holds `roles/artifactregistry.admin` on the seed project the inputs name

### Requirement: No read-only identity reaches the sign-in service's objects
No read-only identity and no run in the `plan` environment SHALL gain any access to the image
repository, the service's account or the sign-in secret, so Plan can't push an image, deploy, or
read the App's secret.

#### Scenario: Nothing new for Plan
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** no planned grant on the repository `tackler`, the account `tackler-web`, the secret `github-app-signin` or of a Cloud Run role (`tacklerRunDeployer` included) or Artifact Registry role names a read-only identity or the `plan` environment
