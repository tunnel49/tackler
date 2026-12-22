## MODIFIED Requirements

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
- **THEN** no planned grant names any of the six accounts other than its state key grant, the grant that lets the `plan` environment or approved Apply runs act as it, its grants on FAST's state buckets or a managed folder in them, for `iac-org-rw`, `iac-pf-rw` and `iac-github-rw` the grants of their stages' configured roles, and for `iac-org-rw` its update of the seed and logs projects and its read of the logs project's roles, and for `iac-github-rw` its deploy grants for the sign-in service (its push to the repository `tackler`, its use of `tackler-web`, `tacklerRunDeployer` and `tacklerRunLister`)
- **AND** no grant on the old state bucket names any of them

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
