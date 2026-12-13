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

### Requirement: Only Tackler's Apps, as their manifests define them, get a key
The App import SHALL refuse, before any Cloud KMS call, an App whose name is not the name of a manifest `config/github/apps/<role>.json`, that is not owned by the repository's owner, or whose permissions or events differ from its manifest.

#### Scenario: An App that isn't Tackler's is refused
- **WHEN** the code is for an App named `someone-else`, or for the labels App owned by another account
- **THEN** it stops with an error naming the App, and makes no Cloud KMS call

#### Scenario: An App with other permissions is refused
- **WHEN** the code is for the labels App with a permission its manifest doesn't give
- **THEN** it stops with an error that says to delete the App and create it again from the bootstrap page, and makes no Cloud KMS call

### Requirement: A bad code or a missing key stops the import
The App import SHALL stop with an error that says what to do, and import nothing, when the code is malformed, when GitHub refuses it, or when the ring doesn't hold exactly one key labelled for the App.

#### Scenario: A malformed code stops before any call
- **WHEN** the code holds anything but letters and digits
- **THEN** it stops before calling GitHub or Cloud KMS

#### Scenario: A code GitHub refuses stops
- **WHEN** GitHub refuses the code (used, or older than an hour)
- **THEN** it stops with an error that says to create the App again, and makes no Cloud KMS call

#### Scenario: No key, or more than one, labelled for the App stops
- **WHEN** the ring holds no key labelled `tackler-role=app-labels`, or two
- **THEN** it stops with an error naming the label, and imports nothing

### Requirement: The App import workflow only runs the command
The workflow "Setup · Import an App key" SHALL be started by hand with the code as its one input, check that whoever started it is an operator before anything else, sign in to Google Cloud as the `app-import` environment, and run the App import once.

#### Scenario: The workflow is started by hand with a code
- **WHEN** the workflow file is read
- **THEN** its only trigger is a manual run with one required input, the code, and its job runs in environment `app-import`

#### Scenario: The operator check comes first
- **WHEN** the workflow file is read
- **THEN** after the checkout, its first step is the operator check, before the Google Cloud sign-in and the App import
