## MODIFIED Requirements

### Requirement: A bad code stops the import
The App import SHALL take the string copied from the setup page, `<App name>:<code>`, and SHALL stop with an error that says what to do, and import nothing, when the string has no App part, its App part is not the name of a manifest `config/github/apps/<role>.json`, its code part is missing or malformed, or GitHub refuses the code; GitHub's answer SHALL be in the error. A string that is wrong in any of these ways but GitHub's refusal SHALL stop before calling GitHub or Cloud KMS.

#### Scenario: A malformed code stops before any call
- **WHEN** the code part holds anything but letters and digits
- **THEN** it stops before calling GitHub or Cloud KMS

#### Scenario: A string without its App stops before any call
- **WHEN** the string is a bare code `a1b2c3d4e5`, or `:a1b2c3d4e5`
- **THEN** it stops with an error that says to copy the whole string from the setup page, before calling GitHub or Cloud KMS

#### Scenario: A string naming an App that isn't Tackler's stops before any call
- **WHEN** the string is `someone-else:a1b2c3d4e5`
- **THEN** it stops with an error that names `someone-else` and says it isn't one of Tackler's Apps, before calling GitHub or Cloud KMS

#### Scenario: A string without its code stops before any call
- **WHEN** the string is `t49-tackler-labels:`
- **THEN** it stops before calling GitHub or Cloud KMS

#### Scenario: Spaces around the string are ignored
- **WHEN** the string is ` t49-tackler-labels:a1b2c3d4e5 ` with a line break at its end
- **THEN** the labels App's key is imported

#### Scenario: A code GitHub refuses stops
- **WHEN** GitHub refuses the code (used, or older than an hour)
- **THEN** it stops with an error that says to create the App again, and imports no key

### Requirement: A code for another App than the one chosen still gives that App its key
When the code is for another of Tackler's Apps than the one the copied string names, the App import SHALL import the key of the App the code is for, report it, and then stop with an error naming both Apps.

#### Scenario: An App other than the one chosen is imported and the run says so
- **WHEN** the string is `t49-tackler-repos:<a code for the labels App>`
- **THEN** the labels App's key is imported and reported, and the run stops with an error naming both Apps

## REMOVED Requirements

### Requirement: The App import workflow only runs the command, named after its App
**Reason**: The App choice goes; the copied string names the App, and the run name can't be taken from it.
**Migration**: Replaced by "The App import workflow only runs the command, started with the copied string".

## ADDED Requirements

### Requirement: The App import workflow only runs the command, started with the copied string
The workflow "Setup · Import an App key" SHALL be started by hand with one input, the string copied from the setup page, check that whoever started it is an operator before anything else, sign in to Google Cloud as the `app-import` environment, and run the App import once. Its run name SHALL hold neither the input nor any part of it; the App import SHALL name the App the string names in its log before any call.

#### Scenario: The workflow is started by hand with the copied string
- **WHEN** the workflow file is read
- **THEN** its only trigger is a manual run with one required input, the string, and its job runs in environment `app-import`

#### Scenario: The run name holds no input
- **WHEN** the workflow file is read
- **THEN** its run name refers to no input

#### Scenario: The log names the App first
- **WHEN** the App import runs with `t49-tackler-labels:a1b2c3d4e5` and Google refuses to list the key ring
- **THEN** its log names `t49-tackler-labels`, and neither the log nor the run summary holds `a1b2c3d4e5`

#### Scenario: The operator check comes first
- **WHEN** the workflow file is read
- **THEN** after the checkout, its first step is the operator check, before the Google Cloud sign-in and the App import
