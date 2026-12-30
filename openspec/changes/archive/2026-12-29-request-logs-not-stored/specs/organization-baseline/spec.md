## ADDED Requirements

### Requirement: Calls to a service leave no stored request log
Stage 0 SHALL keep the seed project from storing the log line Google writes for each call to a
Cloud Run service, since callers decide how many there are and each is paid for. Every other log
SHALL be stored as before, also what a service writes itself.

#### Scenario: The seed project stores no request logs
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a log exclusion is planned in the seed project the inputs name, turned on, that takes the log `run.googleapis.com/requests` and no other
