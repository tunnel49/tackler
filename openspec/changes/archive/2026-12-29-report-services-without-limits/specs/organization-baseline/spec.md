## ADDED Requirements

### Requirement: A Cloud Run service without limits is reported
Stage 0 SHALL have Google check every Cloud Run service in the organization, when it is made or
changed, for a maximum of one instance and at most ten calls at a time. Google SHALL report a
service that lacks either in the audit logs, and SHALL refuse nothing because of it.

#### Scenario: A service without limits is reported
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a rule for Cloud Run services that are made or changed is planned on the organization the inputs name, which allows only a service whose maximum of instances is 1 and whose calls at a time are 1 to 10
- **AND** its policy is planned as a dry run, and not enforced
