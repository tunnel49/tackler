## REMOVED Requirements

### Requirement: Our Grafana gets a receiver and alerts
**Reason**: The program that set up alerts is taken out.
**Migration**: None. What it made at Grafana is deleted by hand.

### Requirement: A second run changes the receiver and the alerts
**Reason**: The program that set up alerts is taken out.
**Migration**: None. What it made at Grafana is deleted by hand.

### Requirement: A query that keeps failing is reported
**Reason**: The program that set up alerts is taken out.
**Migration**: None. What it made at Grafana is deleted by hand.

### Requirement: Alerts that can't be set up fail the program
**Reason**: The program that set up alerts is taken out.
**Migration**: None. What it made at Grafana is deleted by hand.

### Requirement: The receiver's key is never shown
**Reason**: The program that set up alerts is taken out.
**Migration**: None. What it made at Grafana is deleted by hand.

### Requirement: Our Grafana starts a Claude thread when an alert holds
**Reason**: The program that set up alerts is taken out.
**Migration**: None. What it made at Grafana is deleted by hand.

### Requirement: No key to Claude is in the state
**Reason**: The program that set up alerts is taken out.
**Migration**: None. What it made at Grafana is deleted by hand.

## MODIFIED Requirements

### Requirement: The sign-in to our Grafana doesn't outlive the program
The program SHALL sign in to our Grafana with a service account that it makes for itself, whose token lasts ten minutes at most. It SHALL delete
the account before it ends, also when a step fails.

#### Scenario: The service account is gone after a run
- **WHEN** the program has run and exited 0
- **THEN** the service account it made is deleted

#### Scenario: The service account is gone after a failure
- **WHEN** the program is run and Grafana refuses the repository
- **THEN** it fails with Grafana's message, and the service account it made is deleted

#### Scenario: Deleting the service account fails
- **WHEN** the program is run and Grafana refuses to delete the service account
- **THEN** it fails with Grafana's message and the ID of the account to delete by hand, and the output holds no token
