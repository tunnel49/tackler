## REMOVED Requirements

### Requirement: The App import workflow only runs the command
**Reason**: The workflow now also takes the App the code is for, to name the run.
**Migration**: Replaced by the requirement of the same intent below, with two inputs.

## ADDED Requirements

### Requirement: Every import started runs
The workflow "Setup · Import an App key" SHALL run every import that is started, never cancelling a queued one, so that no one-time code expires unused.

#### Scenario: Imports started one after another all run
- **WHEN** the workflow file is read
- **THEN** it has no concurrency group

### Requirement: The App import workflow only runs the command, named after its App
The workflow "Setup · Import an App key" SHALL be started by hand with two inputs, the code and the App it is for (chosen from Tackler's App names), be named after that App, check that whoever started it is an operator before anything else, sign in to Google Cloud as the `app-import` environment, and run the App import once.

#### Scenario: The workflow is started by hand with a code and its App
- **WHEN** the workflow file is read
- **THEN** its only trigger is a manual run with two required inputs, the code and the App (a choice of the four App names), and its job runs in environment `app-import`

#### Scenario: The run is named after the App
- **WHEN** the workflow file is read
- **THEN** its run name holds the chosen App

#### Scenario: The operator check comes first
- **WHEN** the workflow file is read
- **THEN** after the checkout, its first step is the operator check, before the Google Cloud sign-in and the App import

### Requirement: A code for another App than the one chosen still gives that App its key
When the code is for another of Tackler's Apps than the one the run was started for, the App import SHALL import the key of the App the code is for, report it, and then stop with an error naming both Apps.

#### Scenario: An App other than the one chosen is imported and the run says so
- **WHEN** the run is started for `t49-tackler-repos` with a code for the labels App
- **THEN** the labels App's key is imported and reported, and the run stops with an error naming both Apps

