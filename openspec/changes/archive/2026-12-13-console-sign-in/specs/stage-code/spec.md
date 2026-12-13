## MODIFIED Requirements

### Requirement: Stage 0 turns on the seed project's APIs its objects use
Stage 0 SHALL turn on, in the seed project, each API its objects use, one API per object, and
a plan of stage 0 SHALL never turn an API off.

#### Scenario: The APIs stage 0 uses are turned on in the seed project
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the APIs `iam.googleapis.com`, `iamcredentials.googleapis.com`, `sts.googleapis.com`, `cloudkms.googleapis.com`, `storage.googleapis.com`, `secretmanager.googleapis.com`, `cloudresourcemanager.googleapis.com`, `cloudbilling.googleapis.com`, `serviceusage.googleapis.com`, `orgpolicy.googleapis.com`, `logging.googleapis.com`, `essentialcontacts.googleapis.com`, `run.googleapis.com` and `artifactregistry.googleapis.com` are turned on in the seed project the inputs name, each as its own planned object

#### Scenario: An API stage 0 stops managing stays on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned API object is set to leave its API on when the object is removed from stage 0 or destroyed, and to leave on the APIs that depend on it

## ADDED Requirements

### Requirement: Stage 0 makes the console's image repository, identity and secret
Stage 0 SHALL make, in the seed project and its region, the Docker repository `tackler`, the
service account `tackler-console` and the secret `console-github-client-secret`, replicated in the
region only, without any version: the secret's value never enters stage code or state.

#### Scenario: The console's objects are made
- **WHEN** stage 0 is planned with the test inputs
- **THEN** it plans the Docker repository `tackler` in `europe-north1` of the seed project, the service account `tackler-console` and the secret `console-github-client-secret` with one replica in `europe-north1`
- **AND** it plans no secret version, and no stage code holds a `google_secret_manager_secret_version`

### Requirement: Stage 0 runs the console on Cloud Run, from the image by digest
When given the console image's digest, stage 0 SHALL run the Cloud Run service `console` in the
region, from the image `<region>-docker.pkg.dev/<seed>/tackler/console@<digest>`, as
`tackler-console`, with 0 to 1 instances, a request timeout of at most a minute, public ingress
and the console's settings; without a digest it SHALL plan no service.

#### Scenario: The service runs the image by digest
- **WHEN** stage 0 is planned with the test inputs and `console_image` = `sha256:` followed by 64 hex digits
- **THEN** it plans the service `console` in `europe-north1` of the seed project, with that image by digest, the service account `tackler-console`, at least 0 and at most 1 instance, a timeout of at most 60 seconds, ingress from anywhere
- **AND** its settings name the console's address `https://console-<seed project number>.europe-north1.run.app`, the approver's GitHub ID from `config/gcp/org.yaml`, the organization from `repo`, and the secret `console-github-client-secret` of the seed project

#### Scenario: No digest, no service
- **WHEN** stage 0 is planned with the test inputs and no `console_image`
- **THEN** it plans no Cloud Run service and no grant on one

#### Scenario: A malformed digest is refused
- **WHEN** stage 0 is planned with `console_image` = `latest`
- **THEN** the plan fails with a message naming `console_image`
