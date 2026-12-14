## MODIFIED Requirements

### Requirement: The service is given its settings and no secret
The service SHALL be given, under the names the sign-in program reads (change
`signin-web-service`), the approver's GitHub ID from `config/gcp/org.yaml`, the organization
(`owner`), its own address, the sign-in secret's name and the sign-in App's manifest
(`config/github/apps/signin.json`, which holds no secret), and SHALL be given no secret's
value.

#### Scenario: The service's settings
- **WHEN** stage 2 is planned with the stage 2 test inputs and the repository's `config/gcp/org.yaml`
- **THEN** the service's container is given `97741965` as the approver, `tunnel49` as the organization, `https://tackler-123456789012.europe-north1.run.app` as its own address and `projects/t49-seedaa/secrets/github-app-signin` as the secret's name

#### Scenario: The service is given the App's manifest
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** the service's container is given the setting `SIGNIN_MANIFEST`, whose value is JSON equal to `config/github/apps/signin.json`

#### Scenario: No secret reaches the service's configuration
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** no setting of the service's container takes its value from a secret, and the service mounts no volume

## ADDED Requirements

### Requirement: The service keeps its CPU while it runs
The service's instance SHALL keep its CPU between requests, so its own timed work (the sweep that
revokes idle sessions' tokens) runs while the instance does. It SHALL still run at most one
instance and none when it takes no requests.

#### Scenario: CPU is kept between requests
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** the service's container has CPU idling off (`cpu_idle` false)
- **AND** its revision template's minimum instance count is 0 or unset

### Requirement: The App's callback is the service's own address
The sign-in App's manifest SHALL name exactly one callback address, the service's own address
followed by `/callback`; a plan of stage 2 SHALL fail when it doesn't, so the App and the
service can't drift apart.

#### Scenario: A manifest whose callback is the service's address
- **WHEN** stage 2 is planned with the stage 2 test inputs and a manifest whose only callback is `https://tackler-123456789012.europe-north1.run.app/callback`
- **THEN** the plan succeeds

#### Scenario: A manifest whose callback is another address
- **WHEN** stage 2 is planned with the stage 2 test inputs but `seed_project_number` = `999999999999`, the manifest's callback still naming `123456789012`
- **THEN** the plan fails with a message that names `config/github/apps/signin.json`, its callback and `https://tackler-999999999999.europe-north1.run.app/callback`

#### Scenario: The repository's manifest names the seed project's service
- **WHEN** `config/github/apps/signin.json` is read
- **THEN** it names one callback address, of the form `https://tackler-<12 digits>.europe-north1.run.app/callback`

### Requirement: No other Cloud Run resource
No stage SHALL declare a Cloud Run resource other than the service `google_cloud_run_v2_service`:
no v1 service, job, worker pool or domain mapping, whose images Apply wouldn't check.

#### Scenario: Stage code declares no other Cloud Run resource
- **WHEN** the code under every `tofu/<n>-<name>/` directory, its modules included, is read
- **THEN** every declared resource whose type starts with `google_cloud_run` is a `google_cloud_run_v2_service`
