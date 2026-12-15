## ADDED Requirements

### Requirement: The sign-in service's account reads the sign-in secret and lists the keys
The sign-in service's account `tackler-web` SHALL be able to read the versions of the sign-in
secret `github-app-signin` and to list the key ring's keys and their versions' states (the role
`tacklerKeyLister` on the key ring), and SHALL hold no other access: no role on a project,
folder, the organization or billing, no other secret, no use of a key, no bucket, and no other
identity.

#### Scenario: The service's account reads the sign-in secret and lists the keys
- **WHEN** stage 0 is planned with the test inputs
- **THEN** `tackler-web` holds `roles/secretmanager.secretAccessor` on the secret `github-app-signin` and `projects/t49-seedaa/roles/tacklerKeyLister` on the key ring
- **AND** no other planned grant names `tackler-web`

## REMOVED Requirements

### Requirement: The sign-in service's account reads only the sign-in secret
**Reason**: The service now also tells whether each App's key is imported, which needs the key
ring's listing; replaced by "The sign-in service's account reads the sign-in secret and lists the
keys".
**Migration**: None; the grant on the secret stays as it is.
