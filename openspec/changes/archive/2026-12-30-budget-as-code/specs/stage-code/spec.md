## MODIFIED Requirements

### Requirement: Stage 0 turns on the seed project's APIs its objects use
Stage 0 SHALL turn on, in the seed project, each API its objects use, one API per object, and
a plan of stage 0 SHALL never turn an API off.

#### Scenario: The APIs stage 0 uses are turned on in the seed project
- **WHEN** stage 0 is planned with the test inputs
- **THEN** the APIs `iam.googleapis.com`, `iamcredentials.googleapis.com`, `sts.googleapis.com`, `cloudkms.googleapis.com`, `storage.googleapis.com`, `secretmanager.googleapis.com`, `cloudresourcemanager.googleapis.com`, `cloudbilling.googleapis.com`, `serviceusage.googleapis.com`, `orgpolicy.googleapis.com`, `logging.googleapis.com`, `essentialcontacts.googleapis.com`, `artifactregistry.googleapis.com`, `run.googleapis.com`, `billingbudgets.googleapis.com` and `monitoring.googleapis.com` are turned on in the seed project the inputs name, each as its own planned object

#### Scenario: An API stage 0 stops managing stays on
- **WHEN** stage 0 is planned with the test inputs
- **THEN** every planned API object is set to leave its API on when the object is removed from stage 0 or destroyed, and to leave on the APIs that depend on it
