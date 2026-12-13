## Purpose

The App console: a web page that shows, live, whether each of Tackler's GitHub Apps is ready, which
modules each gap blocks by the same rule as Plan, and the step that closes each gap, acting only as
the signed-in owner.

Conventions used in the scenarios below. "The console" is the page's logic run against stand-ins:
a fake GitHub API, a fake Cloud KMS and Secret Manager API, and a fake sign-in exchange, with the
organization `tunnel49`, the repository `tunnel49/tackler`, the key ring
`projects/example-seed/locations/europe-north1/keyRings/example-ring`, and the manifests and client
IDs of `config/github/apps/` (`readonly`, `repos`, `labels`, `planning`, `console`) as the page was
built with them. "Signed in" means signed in to both GitHub (as the approver) and Google. "Every App
is ready" means: each App exists under its manifest's name, owned by `tunnel49`, with exactly its
manifest's permissions and events; each is installed on `tunnel49` for all repositories with those
permissions accepted; `main` holds each `<role>.client-id` and it is the App's client ID; each App
key labelled `tackler-role=app-<role>` (for `console`, the secret labelled
`tackler-role=app-console-secret`) is the only one with its label and has an enabled version.

## ADDED Requirements

### Requirement: The console shows each App's status
For each manifest in `config/github/apps/`, the console SHALL show the App's name and, as ready,
not ready (saying what is wrong) or unknown (saying which sign-in is missing), each of: the App
exists with its manifest's name, owner, permissions and events; it is installed on the
organization for all repositories with the manifest's permissions accepted; its client ID is
recorded on `main` and is the App's; its key (for the console App, its client secret) has an
enabled version.

#### Scenario: Every App is ready
- **WHEN** the console is signed in and every App is ready
- **THEN** it shows each of the five Apps by its manifest's name with all four checks ready, and no module blocked

#### Scenario: An App that doesn't exist
- **WHEN** the console is signed in and GitHub answers 404 for the App named in `config/github/apps/planning.json`
- **THEN** it shows `t49-tackler-tracking` as not existing, and its installation, client ID and key checks as not ready or unknown, never as ready

#### Scenario: An App with other permissions
- **WHEN** the console is signed in and the labels App has `issues: read` where its manifest says `write`, or is owned by another account
- **THEN** it shows the labels App's existence check as not ready, naming the permission that differs (or the owner)

#### Scenario: An installation that doesn't cover what the manifest asks
- **WHEN** the console is signed in and the repos App is not installed on `tunnel49`, and again installed for selected repositories only, and again installed with `administration: read` accepted where its manifest says `write`
- **THEN** each time it shows the repos App's installation check as not ready, saying which: not installed, not on all repositories (naming the repositories left out), or permissions not approved (naming them)

#### Scenario: A client ID that is missing or different
- **WHEN** the console is signed in and `main` has no `config/github/apps/labels.client-id`, and again it holds a client ID other than the labels App's
- **THEN** each time it shows the labels App's client ID check as not ready, naming the file

#### Scenario: A key with no enabled version
- **WHEN** the console is signed in and the key labelled `tackler-role=app-labels` has only a version pending import, and again no key carries that label, and again two keys do
- **THEN** each time it shows the labels App's key check as not ready, naming the label and what was found

#### Scenario: Unknown until signed in
- **WHEN** the console is signed in to GitHub only, and again to Google only
- **THEN** it shows the checks the missing sign-in would read as unknown, naming that sign-in, and makes no request that needs it

### Requirement: The console names the modules each gap blocks, by Plan's rule
The console SHALL name, for each App that isn't ready, the stage 2 modules that Plan leaves out
for it, decided by the same rule as `stage plan 2-workloads` (spec `stage-plan`, "Stage 2 leaves
out a module whose App isn't ready"), and separately the modules whose Apply an installation gap
would stop. The console App's gaps block no module.

#### Scenario: The console and Plan agree
- **WHEN** the console and `stage plan 2-workloads` are given the same manifests, client IDs and App key versions, for each of: every App ready; `planning.client-id` missing; the key labelled `tackler-role=app-planning` with no enabled version; the key labelled `tackler-role=app-readonly` with no enabled version
- **THEN** the modules the console names as left out by Plan are exactly the modules Plan leaves out

#### Scenario: The read-only App blocks every module
- **WHEN** the console is signed in and the key labelled `tackler-role=app-readonly` has no enabled version
- **THEN** it names `repos`, `labels` and `planning` as left out by Plan because of `t49-tackler-plan`

#### Scenario: An installation gap stops Apply, not Plan
- **WHEN** the console is signed in, every App is ready but the labels App is not installed
- **THEN** it names `labels` as a module Apply would stop on, and no module as left out by Plan

#### Scenario: The console App blocks nothing
- **WHEN** the console is signed in and the console App's secret has no enabled version
- **THEN** it shows the console App's key check as not ready and names no module as blocked

### Requirement: Create posts the App's manifest to GitHub
For an App that doesn't exist, the console SHALL offer **Create**, which posts the App's manifest,
with the console's own address to return to, to GitHub's page that creates an App from a manifest
for the organization, with a state that only this browser tab knows. On return, it SHALL accept the
one-time code only with that state.

#### Scenario: Create sends the manifest
- **WHEN** Create is chosen for the planning App
- **THEN** the browser posts a form to `https://github.com/organizations/tunnel49/settings/apps/new` whose `manifest` field holds `config/github/apps/planning.json` with `redirect_url` (and, for the console App, `callback_urls`) set to the console's address, and whose `state` names the App

#### Scenario: A code from elsewhere is refused
- **WHEN** the console is opened with a `code` and a `state` it didn't make in this tab
- **THEN** it says the code wasn't requested from this tab, offers no import, and sends the code nowhere

### Requirement: Import starts Setup · Import an App key as the approver
With a one-time code returned by Create and the console signed in to GitHub, the console SHALL
start the workflow `Setup · Import an App key` on `main` of `tunnel49/tackler` itself, with the
inputs `code` and `app` (the App's name), as the signed-in user, and show a link to the run. Signed
out of GitHub, it SHALL instead show the code with a link to start the workflow by hand.

#### Scenario: The import is started with the code
- **WHEN** the console returns from Create with a valid state for the labels App and code `abc123`, and is signed in to GitHub
- **THEN** it makes exactly one request that starts `app-import.yaml` on `main` with inputs `code=abc123` and `app=t49-tackler-labels`, with the user's token, and shows a link to the workflow's runs

#### Scenario: Without GitHub sign-in the code is shown
- **WHEN** the console returns from Create with a valid state for the console App and is not signed in to GitHub
- **THEN** it shows the code, a button to copy it and a link to `app-import.yaml`, and sends the code nowhere

### Requirement: Install and permission approval are links to GitHub
For an App that exists but isn't installed, the console SHALL link to the App's installation page;
for an installation whose accepted permissions differ from the manifest, to that installation's
page; and for an App whose own permissions differ from its manifest, to the App's permission
settings. It SHALL make no request that installs an App or accepts permissions.

#### Scenario: Links for an install and an approval
- **WHEN** the console is signed in, the repos App exists but isn't installed, and the labels App's installation `42` has permissions not yet approved
- **THEN** it links the repos App to `https://github.com/apps/t49-tackler-repos/installations/new` and the labels App to `https://github.com/organizations/tunnel49/settings/installations/42`
- **AND** it makes no request to GitHub's API other than reads

### Requirement: A repository is added to an installation one at a time
For an installation limited to selected repositories, the console SHALL offer, for each
repository of the organization it doesn't cover, to add that repository, with one request per
repository, as the signed-in user, and then read the installation again. It SHALL remove no
repository.

#### Scenario: Adding a repository left out
- **WHEN** the console is signed in, the labels App's installation `42` is for selected repositories and leaves out `tunnel49/loom` (ID `7`), and Add is chosen for it
- **THEN** it sends one `PUT` to `/user/installations/42/repositories/7` with the user's token and then shows the installation as read again
- **AND** it sends no other `PUT`, `PATCH` or `DELETE`

### Requirement: The console acts only as the signed-in owner
Every request the console makes SHALL go to GitHub's API, to Google's Cloud KMS or Secret Manager
API, to Google's sign-in, or to the console service's sign-in exchange, and SHALL carry only the
signed-in user's own tokens. It SHALL never hold, ask for or sign with an App's private key, never
ask for an installation token, and read Google only as listing keys, key versions and secret
version states, never a secret's value.

#### Scenario: Only the user's tokens, only allowed hosts
- **WHEN** the console is signed in and shows the status of every App, with every App ready and again with every check failing
- **THEN** every request it made went to the fake GitHub API, the fake Google APIs or the fake exchange, every authenticated one with the user's GitHub or Google token
- **AND** none asked for an installation token or an App's own login, and none read a key's material, a public key or a secret version's payload

### Requirement: Tokens stay in the tab
The console SHALL keep the user's tokens only in the browser tab's session storage, which it SHALL
clear on sign-out and when a token expires, and SHALL never put a token in local storage, a
cookie, a URL or what it shows.

#### Scenario: Tokens are kept only for the tab
- **WHEN** the console signs in to GitHub and Google, shows the status, and signs out
- **THEN** while signed in, the tokens were in session storage only, and in no local storage entry, cookie, address or shown text
- **AND** after sign-out, session storage holds no token
