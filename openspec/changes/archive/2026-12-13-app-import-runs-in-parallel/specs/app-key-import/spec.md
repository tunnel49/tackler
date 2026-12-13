## ADDED Requirements

### Requirement: Every import started runs
The workflow "Setup · Import an App key" SHALL run every import that is started, never cancelling a queued one, so that no one-time code expires unused.

#### Scenario: Imports started one after another all run
- **WHEN** the workflow file is read
- **THEN** it has no concurrency group
