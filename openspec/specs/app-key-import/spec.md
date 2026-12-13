# app-key-import Specification

## Purpose

Put a GitHub App's private key into Cloud KMS from the one-time code GitHub gives back after creating one of Tackler's Apps from its manifest, without the key ever being shown or kept outside the run and Cloud KMS.

## Requirements

### Requirement: A code from the bootstrap page becomes the App's key in Cloud KMS
Given the one-time code GitHub gives back after creating one of Tackler's Apps from its manifest, the App import SHALL import the App's private key as a new version of the one Cloud KMS key on the key ring labelled `tackler-role=app-<role>`, and report the App, the key version, its client ID with the file `config/github/apps/<role>.client-id` to add, and the App's install link, in the run summary and the log.

#### Scenario: A code becomes a key version
- **WHEN** the App import runs with a code for the App named in `config/github/apps/labels.json`, owned by the repository's owner, with exactly the permissions and events of `config/github/apps/labels.json`, and the ring holds one key labelled `tackler-role=app-labels`
- **THEN** the App's private key is imported as a new version of that key
- **AND** the run summary and the log name the App, the new version, the client ID with the file `config/github/apps/labels.client-id` and the install link, and it exits 0

#### Scenario: The private key is never shown or kept
- **WHEN** the App import runs with a valid code
- **THEN** no part of the private key, the client secret or the webhook secret appears in its output or the run summary
- **AND** no file holding the private key remains afterwards

### Requirement: Only Tackler's Apps, as their manifests define them, get a key imported
The App import SHALL refuse, importing nothing, an App whose name is not the name of a manifest `config/github/apps/<role>.json`, that is not owned by the repository's owner, or whose permissions or events differ from its manifest.

#### Scenario: An App that isn't Tackler's is refused
- **WHEN** the code is for an App named `someone-else`, or for the labels App owned by another account
- **THEN** it stops with an error naming the App, and imports no key

#### Scenario: An App with other permissions is refused
- **WHEN** the code is for the labels App with a permission its manifest doesn't give
- **THEN** it stops with an error that says to delete the App and create it again from the bootstrap page, and imports no key

### Requirement: A bad code stops the import
The App import SHALL stop with an error that says what to do, and import nothing, when the code is malformed or GitHub refuses it; GitHub's answer SHALL be in the error.

#### Scenario: A malformed code stops before any call
- **WHEN** the code holds anything but letters and digits
- **THEN** it stops before calling GitHub or Cloud KMS

#### Scenario: A code GitHub refuses stops
- **WHEN** GitHub refuses the code (used, or older than an hour)
- **THEN** it stops with an error that says to create the App again, and imports no key

### Requirement: Google's side is checked before the code is used
Before GitHub redeems the one-time code, the App import SHALL find exactly one key labelled `tackler-role=app-<role>` for every App manifest and make an active import job; when either fails it SHALL stop with Google's reason, say that the code was not used, and not call GitHub.

#### Scenario: No key, or more than one, labelled for the App stops
- **WHEN** the ring holds no key labelled `tackler-role=app-labels`, or two
- **THEN** it stops with an error naming the label, imports nothing, and makes no request to GitHub

#### Scenario: A key ring Google won't open keeps the code
- **WHEN** gcloud refuses to list the key ring, or to make the import job, printing its reason
- **THEN** it stops with an error that holds gcloud's reason and says the same code can be used again, and makes no request to GitHub

### Requirement: The import acts as the job's Google sign-in
The App import SHALL run every Cloud KMS call with the job's environment, so that it acts as the Google sign-in the workflow made and uses the workflow's settings for gcloud.

#### Scenario: The import acts as the job's Google sign-in
- **WHEN** the App import runs with the sign-in's credential file and `CLOUDSDK_PYTHON` in its environment
- **THEN** every gcloud call it makes has both in its environment

### Requirement: The App import workflow only runs the command
The workflow "Setup · Import an App key" SHALL be started by hand with the code as its one input, check that whoever started it is an operator before anything else, sign in to Google Cloud as the `app-import` environment, and run the App import once.

#### Scenario: The workflow is started by hand with a code
- **WHEN** the workflow file is read
- **THEN** its only trigger is a manual run with one required input, the code, and its job runs in environment `app-import`

#### Scenario: The operator check comes first
- **WHEN** the workflow file is read
- **THEN** after the checkout, its first step is the operator check, before the Google Cloud sign-in and the App import

### Requirement: Every import started runs
The workflow "Setup · Import an App key" SHALL run every import that is started, never cancelling a queued one, so that no one-time code expires unused.

#### Scenario: Imports started one after another all run
- **WHEN** the workflow file is read
- **THEN** it has no concurrency group
