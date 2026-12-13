## MODIFIED Requirements

### Requirement: Google's side is checked before the code is used
Before GitHub redeems the one-time code, the App import SHALL find exactly one key labelled
`tackler-role=app-<role>` for every App manifest but the console's, exactly one secret labelled
`tackler-role=app-console-secret`, and make an active import job; when any of these fails it SHALL
stop with Google's reason, say that the code was not used, and not call GitHub.

#### Scenario: No key, or more than one, labelled for the App stops
- **WHEN** the ring holds no key labelled `tackler-role=app-labels`, or two
- **THEN** it stops with an error naming the label, imports nothing, and makes no request to GitHub

#### Scenario: No console secret, or more than one, stops
- **WHEN** the seed project holds no secret labelled `tackler-role=app-console-secret`, or two
- **THEN** it stops with an error naming the label, imports nothing, and makes no request to GitHub

#### Scenario: A key ring Google won't open keeps the code
- **WHEN** gcloud refuses to list the key ring, or to make the import job, printing its reason
- **THEN** it stops with an error that holds gcloud's reason and says the same code can be used again, and makes no request to GitHub

### Requirement: The App import workflow only runs the command, named after its App
The workflow "Setup · Import an App key" SHALL be started by hand with two inputs, the code and the
App it is for (chosen from Tackler's App names), be named after that App, check that whoever started
it is an operator before anything else, sign in to Google Cloud as the `app-import` environment, and
run the App import once.

#### Scenario: The workflow is started by hand with a code and its App
- **WHEN** the workflow file is read
- **THEN** its only trigger is a manual run with two required inputs, the code and the App (a choice of the five App names, `t49-tackler-console` among them), and its job runs in environment `app-import`

#### Scenario: The run is named after the App
- **WHEN** the workflow file is read
- **THEN** its run name holds the chosen App

#### Scenario: The operator check comes first
- **WHEN** the workflow file is read
- **THEN** after the checkout, its first step is the operator check, before the Google Cloud sign-in and the App import

## ADDED Requirements

### Requirement: The console App's import keeps its client secret and drops its key
When the code is for the console App (named in `config/github/apps/console.json`), the App import
SHALL add the App's client secret as a new version of the one secret labelled
`tackler-role=app-console-secret`, keep the App's private key nowhere, and report the App, the new
secret version, its client ID with the file `config/github/apps/console.client-id` to add, and the
App's install link.

#### Scenario: The console App's code becomes a secret version
- **WHEN** the App import runs with a code for the console App, owned by the repository's owner, with exactly the permissions and events of `config/github/apps/console.json`
- **THEN** the client secret is added as a new version of the secret labelled `tackler-role=app-console-secret`, and no Cloud KMS key gets a version
- **AND** the run summary and the log name the App, the new secret version, the client ID with the file `config/github/apps/console.client-id` and the install link, and it exits 0

#### Scenario: Neither the secret nor the key is shown or kept
- **WHEN** the App import runs with a valid code for the console App
- **THEN** no part of the private key, the client secret or the webhook secret appears in its output, the run summary or any gcloud argument
- **AND** no file holding the private key or the client secret remains afterwards
