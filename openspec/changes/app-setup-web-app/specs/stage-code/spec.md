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

### Requirement: Stage 0 runs the console service in the seed project
Stage 0 SHALL make, in the seed project and the key ring's location, the service account
`tackler-console`, an image repository, the secret `console-github-client-secret` labelled
`tackler-role=app-console-secret` with no version, and a Cloud Run service `console` that runs the
image by the digest its inputs give, as `tackler-console`, callable by anyone. Stage 0 SHALL hold
no secret value, and make nothing else callable by anyone.

#### Scenario: The console service runs the planned image
- **WHEN** stage 0 is planned with the test inputs and the console image digest `sha256:aaa…`
- **THEN** a Cloud Run service `console` is planned in the seed project, in `europe-north1`, running the image with digest `sha256:aaa…` from the console's image repository, as `tackler-console`
- **AND** one grant lets `allUsers` call that service, and no other planned grant names `allUsers` or `allAuthenticatedUsers`

#### Scenario: The client secret's container has no value
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the secret `console-github-client-secret` is planned, labelled `tackler-role=app-console-secret`, `managed-by=tackler` and `tackler-stage=0-bootstrap`
- **AND** no secret version is planned, and no input of stage 0 holds a secret value

#### Scenario: A stage 0 plan needs the console image
- **WHEN** stage 0 is planned with the test inputs but no console image digest, and again with one that is not a `sha256:` digest
- **THEN** the plan fails naming the console image input, and nothing is planned
