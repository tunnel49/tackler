## REMOVED Requirements

### Requirement: Stage 2's read-write identity can deploy the sign-in service
**Reason**: Its scenario "The deployer role reaches only the service tackler" no longer holds: the condition on the service's name didn't match it in Cloud Run.
**Migration**: Replaced by "Stage 2's read-write identity deploys the sign-in service", the same with both Cloud Run roles granted without a condition.

## ADDED Requirements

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
- **WHEN** stage 0 is planned with the test inputs and the repository's `config/gcp/org.yaml`
- **THEN** `tackler-workloads-rw` holds the custom role `tacklerRunDeployer` of the seed project the inputs name, on that project, and the custom role `tacklerRunLister` of that project, on that project
- **AND** `tacklerRunDeployer` holds exactly `run.services.get`, `run.services.update`, `run.services.delete`, `run.services.getIamPolicy`, `run.revisions.get`, `run.revisions.list`, `run.configurations.get`, `run.configurations.list`, `run.routes.get` and `run.routes.list`
- **AND** `tacklerRunLister` holds exactly `run.services.list`, `run.services.create`, `run.services.setIamPolicy`, `run.operations.get`, `run.operations.list` and `run.locations.list`
- **AND** no planned grant gives `tackler-workloads-rw` a predefined Cloud Run role (`roles/run.*`)

#### Scenario: The Cloud Run roles are granted without a condition
- **WHEN** stage 0 is planned with the test inputs
- **THEN** neither the grant of `tacklerRunDeployer` nor that of `tacklerRunLister` to `tackler-workloads-rw` has a condition
