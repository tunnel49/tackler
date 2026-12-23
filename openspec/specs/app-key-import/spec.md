# app-key-import Specification

## Purpose

Put a GitHub App's private key into Cloud KMS from the one-time code GitHub gives back after creating one of Tackler's Apps from its manifest, without the key ever being shown or kept outside the run and Cloud KMS.

## Requirements

### Requirement: A code from the bootstrap page becomes the App's key in Cloud KMS
Given the one-time code GitHub gives back after creating one of Tackler's Apps but the sign-in App from its manifest, the App import SHALL import the App's private key as a new version of the one Cloud KMS key labelled `tackler-role=app-<role>`, and report the App, the key version, its client ID with the file `config/github/apps/<role>.client-id` to add, and the App's install link, in the run summary and the log.

#### Scenario: A code becomes a key version
- **WHEN** the App import runs with a code for the App named in `config/github/apps/labels.json`, owned by the repository's owner, with exactly the permissions and events of `config/github/apps/labels.json`, and the ring holds one key labelled `tackler-role=app-labels`
- **THEN** the App's private key is imported as a new version of that key
- **AND** the run summary and the log name the App, the new version, the client ID with the file `config/github/apps/labels.client-id` and the install link, and it exits 0

#### Scenario: The private key is never shown or kept
- **WHEN** the App import runs with a valid code
- **THEN** no part of the private key, the client secret or the webhook secret appears in its output or the run summary
- **AND** no file holding the private key remains afterwards

### Requirement: Only Tackler's Apps, as their manifests define them, get a key imported
The App import SHALL refuse, importing and storing nothing, an App whose name is not the name of a manifest `config/github/apps/<role>.json`, that is not owned by the repository's owner, whose permissions or events differ from its manifest, that GitHub's answer shows as public or with a webhook URL, or whose callback or redirect addresses in GitHub's answer differ from its manifest's. The error SHALL name GitHub's values.

#### Scenario: An App that isn't Tackler's is refused
- **WHEN** the code is for an App named `someone-else`, or for the labels App owned by another account
- **THEN** it stops with an error naming the App, and imports no key

#### Scenario: An App with other permissions is refused
- **WHEN** the code is for the labels App with a permission its manifest doesn't give
- **THEN** it stops with an error that says to delete the App and create it again from the bootstrap page, and imports no key

#### Scenario: A public App is refused
- **WHEN** the code is for the labels App, and again for the sign-in App, and GitHub's answer shows the App as public
- **THEN** it stops with an error that says GitHub shows the App as public and to delete it and create it again from the bootstrap page
- **AND** it imports no key, adds no secret version and exits 1

#### Scenario: An App with a webhook URL is refused
- **WHEN** the code is for the labels App, and again for the sign-in App, and GitHub's answer holds the webhook URL `https://hooks.example.test/github`
- **THEN** it stops with an error that names `https://hooks.example.test/github` and says to delete the App and create it again from the bootstrap page
- **AND** it imports no key and adds no secret version

#### Scenario: An App whose callback address differs from its manifest is refused
- **WHEN** the code is for the sign-in App and GitHub's answer holds the callback URL `https://elsewhere.example.test/callback` where its manifest has another
- **THEN** it stops with an error that names `https://elsewhere.example.test/callback` and the manifest's address
- **AND** it adds no secret version

#### Scenario: An App with a callback address its manifest has not is refused
- **WHEN** the code is for the labels App and GitHub's answer holds a callback or redirect URL, which the labels manifest has not
- **THEN** it stops with an error that names GitHub's address, and imports no key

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

### Requirement: Google's side is checked before the code is used
Before GitHub redeems the one-time code, the App import SHALL find exactly one key labelled `tackler-role=app-<role>` for every App manifest but the sign-in App's, make an active import job, and confirm with Google that the run may add a version to the secret `github-app-signin`; when any of these fails it SHALL stop with Google's reason, say that the code was not used, and not call GitHub.

#### Scenario: No key, or more than one, labelled for the App stops
- **WHEN** the ring holds no key labelled `tackler-role=app-labels`, or two
- **THEN** it stops with an error naming the label, imports nothing, and makes no request to GitHub

#### Scenario: A key ring Google won't open keeps the code
- **WHEN** gcloud refuses to list the key ring, or to make the import job, printing its reason
- **THEN** it stops with an error that holds gcloud's reason and says the same code can be used again, and makes no request to GitHub

#### Scenario: No key is looked for the sign-in App
- **WHEN** the App import runs with a valid code for the labels App, the ring holds one key for each of the other four Apps and none labelled `tackler-role=app-signin`
- **THEN** the labels App's key is imported and it exits 0

#### Scenario: A sign-in secret the run can't add to keeps the code
- **WHEN** Google answers that the run may not add a version to `github-app-signin`, or that the secret doesn't exist, or refuses the check with its reason
- **THEN** it stops with an error that names `github-app-signin`, holds Google's reason when Google gave one, and says the same code can be used again
- **AND** it makes no request to GitHub, whichever App the run was started for

### Requirement: The import acts as the job's Google sign-in
The App import SHALL run every Cloud KMS call with the job's environment, so that it acts as the Google sign-in the workflow made and uses the workflow's settings for gcloud.

#### Scenario: The import acts as the job's Google sign-in
- **WHEN** the App import runs with the sign-in's credential file and `CLOUDSDK_PYTHON` in its environment
- **THEN** every gcloud call it makes has both in its environment

### Requirement: A code for another App than the one chosen still gives that App its key
When the code is for another of Tackler's Apps than the one the copied string names, the App import SHALL import the key of the App the code is for, report it, and then stop with an error naming both Apps.

#### Scenario: An App other than the one chosen is imported and the run says so
- **WHEN** the string is `t49-tackler-repos:<a code for the labels App>`
- **THEN** the labels App's key is imported and reported, and the run stops with an error naming both Apps

### Requirement: Every import started runs
The workflow "Setup · Import an App key" SHALL run every import that is started, never cancelling a queued one, so that no one-time code expires unused.

#### Scenario: Imports started one after another all run
- **WHEN** the workflow file is read
- **THEN** it has no concurrency group

### Requirement: The sign-in App's client ID and secret become a version of its secret
For a code of the sign-in App (`config/github/apps/signin.json`, `t49-tackler-signin`), the App import SHALL add one version to the Secret Manager secret `github-app-signin` holding the JSON object `{"client_id": …, "client_secret": …}` from GitHub's answer, import no key, and report the App, the secret and its new version, and the App's install link in the run summary and the log.

#### Scenario: A sign-in code becomes a secret version
- **WHEN** the App import runs with a code for `t49-tackler-signin`, owned by the repository's owner, with exactly the permissions, events and callback URL of `config/github/apps/signin.json`
- **THEN** one version is added to `github-app-signin`, holding a JSON object with exactly `client_id` and `client_secret`, equal to GitHub's answer
- **AND** no Cloud KMS key version is imported
- **AND** the run summary and the log name the App, `github-app-signin`, the new version and the install link, ask for no client-id file, and it exits 0

#### Scenario: The sign-in App's manifest is what the import checks
- **WHEN** the repository's `config/github/apps/signin.json` is read
- **THEN** it names `t49-tackler-signin`, gives organization administration read and metadata read only, no events, no webhook, is not public, and has one callback URL `https://tackler-<seed project number>.europe-north1.run.app/callback`

### Requirement: The sign-in App's private key and secrets are never shown or kept
For the sign-in App, the App import SHALL keep GitHub's private key and webhook secret nowhere and SHALL put the client secret only into the new secret version: never in its output, the run summary, a file, or the arguments of a program it runs.

#### Scenario: The sign-in App's key and secrets stay out of sight
- **WHEN** the App import runs with a valid code for `t49-tackler-signin`
- **THEN** no part of the private key, the client secret or the webhook secret appears in its output, the run summary or the arguments of any program it runs
- **AND** no file holding the private key or the client secret remains afterwards, and no part of the private key or webhook secret is given to any program it runs

### Requirement: A version the sign-in secret refuses says the code is used
When Google refuses to add the sign-in App's version after GitHub has redeemed the code, or answers without naming the new version, the App import SHALL stop with Google's reason or say that Google's answer names no version, show no secret, and say that the code is used up: delete the App and create it again from the bootstrap page.

#### Scenario: Google refuses the new version
- **WHEN** the App import runs with a valid code for `t49-tackler-signin` and Google refuses to add the version, printing `PERMISSION_DENIED` on standard error
- **THEN** it stops with an `::error::` line that holds Google's message and says to delete the App and create it again from the bootstrap page
- **AND** no part of the client secret appears in its output

#### Scenario: Google's answer names no new version
- **WHEN** the App import runs with a valid code for `t49-tackler-signin` and Google answers the new version without its name
- **THEN** it stops with an `::error::` line that says Google's answer names no version of `github-app-signin` and says to delete the App and create it again from the bootstrap page
- **AND** it reports no stored client ID and secret, no part of the client secret appears in its output, and it exits 1

### Requirement: The job's Google access token is masked in the log
The App import SHALL tell the runner to mask the Google access token it uses for Secret Manager before it writes any line that could hold it, and SHALL never write the token otherwise.

#### Scenario: The Google access token is masked before it can show
- **WHEN** the App import runs with a valid code, for the labels App and again for the sign-in App
- **THEN** its output holds an `::add-mask::` line for the token before any other line that holds the token
- **AND** the token appears nowhere else in its output, standard error or the run summary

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

### Requirement: The App import workflow takes its settings from the branch `environment`
`.github/workflows/app-import.yaml` SHALL take the key ring, the project and the sign-in provider from
`bootstrap.env` on the
branch `environment`, as Plan does (spec `plan-run`), and SHALL read no
repository variable.

#### Scenario: The import's settings come from the branch `environment`
- **WHEN** `.github/workflows/app-import.yaml` is read as text
- **THEN** exactly one step of the job `import` checks out `refs/heads/environment` into the directory `environment`, and the next one appends `environment/bootstrap.env` to `GITHUB_ENV` and does nothing else, both after the checkout of the code and before the sign-in
- **AND** the sign-in takes its provider from `env.WIF_PROVIDER` and its project from `env.SEED_PROJECT`, and no line of the file sets one of the names in `bootstrap.env`
- **AND** of repository variables (`vars.`) the file reads none
