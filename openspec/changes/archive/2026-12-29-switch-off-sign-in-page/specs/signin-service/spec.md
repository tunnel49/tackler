## REMOVED Requirements

### Requirement: Anyone can reach the service without an access grant
**Reason**: nobody uses the page, and an address open to the internet can be flooded with calls.
**Migration**: replaced by "The service is switched off".

## ADDED Requirements

### Requirement: The service is switched off
The service SHALL take no call from the internet, and Google SHALL ask every other caller for a login
with a right to call it. No stage SHALL grant anyone that right, nor grant anything to `allUsers` or
`allAuthenticatedUsers`.

#### Scenario: The service lets nobody in
- **WHEN** stage 2 is planned with the stage 2 test inputs
- **THEN** the service has its invoker IAM check on and takes traffic only from inside Google Cloud

#### Scenario: No public grant
- **WHEN** the code under every `tofu/<n>-<name>/` directory, its modules included, is read
- **THEN** no resource names `allUsers` or `allAuthenticatedUsers`, and no Cloud Run IAM resource is declared
