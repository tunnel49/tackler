## MODIFIED Requirements

### Requirement: The service is given its settings and no secret
The service SHALL be given, under the names the sign-in program reads (change
`signin-web-service`), the approver's GitHub ID from `tackler.approver_github_id` in
`config/gcp/org-setup/defaults.yaml`, the organization
(`owner`), its own address, the sign-in secret's name and the sign-in App's manifest
(`config/github/apps/signin.json`, which holds no secret), and SHALL be given no secret's
value.

#### Scenario: The service's settings
- **WHEN** stage 2 is planned with the stage 2 test inputs and the repository's `config/gcp/org-setup/`
- **THEN** the service's container is given `97741965` as the approver, `tunnel49` as the organization, `https://tackler-123456789012.europe-north1.run.app` as its own address and `projects/t49-seedaa/secrets/github-app-signin` as the secret's name

#### Scenario: The service is given the App's manifest
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** the service's container is given the setting `SIGNIN_MANIFEST`, whose value is JSON equal to `config/github/apps/signin.json`

#### Scenario: No secret reaches the service's configuration
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** no setting of the service's container takes its value from a secret, and the service mounts no volume

