# signin-service Specification

## Purpose

Where and how Tackler's sign-in service runs: the image repository and the service's own
account that stage 0 makes in the seed project, and the Cloud Run service that stage 2 runs
from them.

Conventions used in the scenarios below. Stage 0 is planned with its test inputs (spec
`stage-code`), whose seed project is `t49-seedaa`. "The stage 2 test inputs" are stage 2's
inputs as its stage tests give them, with `seed_project` = `t49-seedaa`, `seed_project_number`
= `123456789012`, `owner` = `tunnel49` and `signin_image` = `sha256:` followed by 64 `a`. "The
region" is stage 0's location, `europe-north1`. "The sign-in secret" is the secret
`github-app-signin` that stage 0 makes (change `signin-app-secret`).

## Requirements

### Requirement: Stage 0 makes the image repository
Stage 0 SHALL make one Artifact Registry repository for Docker images, named `tackler`, in the
seed project and the region. The repository and every grant on it SHALL be made only after the
grant of `roles/artifactregistry.admin` on the seed project to `tackler-bootstrap-rw`, which
applies stage 0 and may receive that role in the same run.

#### Scenario: The image repository is planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a Docker repository `tackler` is planned in project `t49-seedaa`, location `europe-north1`

#### Scenario: The repository waits for stage 0's own Artifact Registry role
- **WHEN** stage 0's dependency graph is read with the test inputs
- **THEN** the repository `tackler` and every grant on it come after the grant of `roles/artifactregistry.admin` on the seed project to `tackler-bootstrap-rw`

### Requirement: Stage 0 makes the service's own account
Stage 0 SHALL make the service account `tackler-web` in the seed project, for the sign-in
service to run as.

#### Scenario: The service's account is planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the service account `tackler-web` is planned in project `t49-seedaa`

### Requirement: Stage 2 runs the sign-in service from the built image
Stage 2 SHALL run one Cloud Run service named `tackler` in the seed project and the region, from
the image whose digest it is given, in stage 0's repository, named by digest only, run as
stage 0's account `tackler-web`.

#### Scenario: The service is planned
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** a Cloud Run service `tackler` is planned in project `t49-seedaa`, location `europe-north1`
- **AND** its one container's image is `europe-north1-docker.pkg.dev/t49-seedaa/tackler/signin@sha256:` followed by 64 `a`
- **AND** it runs as `tackler-web@t49-seedaa.iam.gserviceaccount.com`

#### Scenario: An image not named by digest is refused
- **WHEN** stage 2 is planned with the stage 2 test inputs but `signin_image` = `latest`, and again `sha256:abc`
- **THEN** each plan fails naming the input `signin_image`, and nothing is planned

#### Scenario: Stage 2 names what stage 0 makes
- **WHEN** stage 0 is planned with the test inputs and stage 2 with the stage 2 test inputs
- **THEN** the image's repository in stage 2 is stage 0's repository `tackler` (same project and location), and the service's account is the email of stage 0's account `tackler-web`

### Requirement: The service runs at most one instance
The service SHALL never run more than one instance, across all its revisions, because its
sessions live in one instance's memory.

#### Scenario: One instance at most
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** the service's maximum instance count, for all revisions together, is 1, and its revision template's maximum instance count is 1

### Requirement: Anyone can reach the service without an access grant
The service SHALL take requests from anyone on the internet without an IAM check, by turning the
invoker check off, and no stage SHALL grant anything to `allUsers` or `allAuthenticatedUsers`.

#### Scenario: The invoker check is off and ingress is open
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** the service has its invoker IAM check disabled and takes traffic from all sources

#### Scenario: No public grant
- **WHEN** the code under every `tofu/<n>-<name>/` directory, its modules included, is read
- **THEN** no resource names `allUsers` or `allAuthenticatedUsers`, and no Cloud Run IAM resource is declared

### Requirement: The service is given its settings and no secret
The service SHALL be given, under the names the sign-in program reads (change
`signin-web-service`), the approver's GitHub ID from `config/gcp/org.yaml`, the organization
(`owner`), its own address and the sign-in secret's name, and SHALL be given no secret's
value.

#### Scenario: The service's settings
- **WHEN** stage 2 is planned with the stage 2 test inputs and the repository's `config/gcp/org.yaml`
- **THEN** the service's container is given `97741965` as the approver, `tunnel49` as the organization, `https://tackler-123456789012.europe-north1.run.app` as its own address and `projects/t49-seedaa/secrets/github-app-signin` as the secret's name

#### Scenario: No secret reaches the service's configuration
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** no setting of the service's container takes its value from a secret, and the service mounts no volume

### Requirement: The service is marked as stage 2's
The service SHALL carry the labels `managed-by=tackler` and `tackler-stage=2-workloads`.

#### Scenario: The service's labels
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** the service carries `managed-by=tackler` and `tackler-stage=2-workloads`
