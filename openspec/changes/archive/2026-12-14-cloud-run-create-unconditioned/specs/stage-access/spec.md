## MODIFIED Requirements

### Requirement: Stage 2's read-write identity can deploy the sign-in service
`tackler-workloads-rw` SHALL be able to push images to the repository `tackler`, act as
`tackler-web`, and deploy the Cloud Run service `tackler` in the seed project, with no
predefined Cloud Run role. The last SHALL come from two custom roles of the seed project:
`tacklerRunDeployer`, limited by an IAM condition to that service, and `tacklerRunLister`, for
what is checked on the project or location or before the service exists (its create, with its
invoker setting).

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

#### Scenario: The deployer role reaches only the service tackler
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the grant of `tacklerRunDeployer` to `tackler-workloads-rw` has an IAM condition whose expression is `resource.name == "projects/t49-seedaa/locations/europe-north1/services/tackler" || resource.name.startsWith("projects/t49-seedaa/locations/europe-north1/services/tackler/")`
- **AND** the grant of `tacklerRunLister` has no condition
