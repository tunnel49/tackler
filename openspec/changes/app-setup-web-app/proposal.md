## Why

Tackler keeps one GitHub App per module plus the read-only App (tackler#9), and GitHub makes each
App's creation, installation and permission approval a click by a person. Today the owner finds
what is missing only on a Plan run page (PR #104's "modules left out"), then works through the
static App bootstrap page, copies a one-time code into a workflow by hand and edits installations
on GitHub. The owner approved (tackler#9, 2026-12-13) a web app, the **App console**, that shows
each App's live status and the modules each gap blocks, by the same rule as Plan, and drives every
step that GitHub allows to be driven.

## What Changes

- **The App console**, a web page built from Tackler's own Go code compiled to WebAssembly, so
  its readiness rule and manifest check are Plan's and can't drift. For each App in
  `config/github/apps/` it shows, live: the App exists with its manifest's name, owner and
  permissions; it is installed on the organization, on every repository, with the manifest's
  permissions accepted; its client ID is recorded on `main` and matches; its key (for the console's
  own App, its client secret) has an enabled version. It names the modules Plan leaves out for each
  gap (the rule of PR #104) and, separately, the modules an installation gap would stop at Apply.
- **Its actions**, one per gap:
  - **Create** posts the manifest to GitHub's "create an App from a manifest" page, as the
    bootstrap page does today.
  - **Import the key** starts `Setup · Import an App key` itself, with the one-time code and the
    App's name: no copying. Starting it as the signed-in approver is the approval, as today.
  - **Add a repository** to an existing installation that is limited to selected repositories, one
    repository per request.
  - **Install** and **Approve permissions** are links to GitHub's own pages: GitHub has no API for a
    first installation or for accepting new permissions.
- **Sign-in as the owner, never as an App.** Google sign-in happens in the browser (Google Identity
  Services, a short-lived token with the owner's own Cloud KMS read). GitHub sign-in is the user
  authorization of a new App, `t49-tackler-console`, through one small backend that only swaps
  GitHub's sign-in code for the approver's user token: GitHub's token endpoint allows no browser
  calls and needs a client secret. The console App keeps no private key, so it can never act on its
  own. Tokens live only in the tab's session storage.
- **The console service**, a Cloud Run service in the seed project, managed by stage 0: it serves
  the page and the sign-in exchange from one origin of its own, holds GitHub's client secret only
  through Secret Manager, and accepts sign-ins only from its own origin and only for the approver.
  Its image is built from the checkout the same way at Plan and Apply, so stage 0's plan names
  exactly the code Apply deploys.
- **Stage 0** turns on Cloud Run and Artifact Registry in the seed project, makes the console's
  service account, image repository, service and client secret, lets approved `app-import` runs add
  versions to that secret, and lets the configured console readers' group list the key ring's keys
  and versions and the secret's version states, nothing more.
- **App import** learns the console App: its client secret becomes a new version of the console's
  secret, its private key is dropped, and the workflow offers five App names.
- **Object writes**: the blanket ban on GitHub `PUT` is narrowed to a list of allowed per-item
  paths, holding the one the console needs (add one repository to an installation), as the
  `no-whole-object-overwrites` design said the first need would do.
- **Upstream errors**: a failed GitHub, Google or sign-in call shows its own message on the page.
- Not in this change: the catalogue view (#93), Temporal status (loom#145), committing client IDs
  from the console, removing repositories from an installation (no manifest asks for fewer than all
  repositories).

## Owner steps that can't be avoided

Each is a click or a short form on GitHub or Google, doable on a phone; none is repeated per run.

1. **Choose** the open choices in design.md marked "owner to choose" (hosting, project).
2. **Once, after stage 0 with this change is applied:** in the Google Cloud console of the seed
   project, set up the OAuth consent screen (Google Auth Platform, user type Internal) and create an
   OAuth client of type Web application whose authorised JavaScript origin is the console's URL;
   send its client ID (not a secret) to be committed. Google has no API for either.
3. **Once:** open the console, tap **Create** for `t49-tackler-console` and confirm on GitHub; then,
   since no one can sign in to GitHub yet, start `Setup · Import an App key` with the code the
   console shows (the only time a code is copied), and install the console App with the link shown.
4. **Each session:** sign in with GitHub and with Google (consent once per App and client).
5. **Per App, when the console shows the gap:** confirm **Create** on GitHub; follow **Install** or
   **Approve permissions** to GitHub's page and confirm; commit the client ID that the import run
   names (as today).
6. **Each change to a manifest's permissions:** change the App's permissions on GitHub's settings
   page (the console links it), then approve them on the installation. GitHub has no API for
   either.

## Capabilities

### New Capabilities

- `app-console`: the App console page: each App's status, the modules each gap blocks, its
  actions, its sign-in, and what it sends where.
- `console-sign-in`: the console service's GitHub sign-in exchange: only the code for a user token,
  only from the console's origin, only for the approver.
- `console-image`: the console service's image, built from the checkout, the same at Plan and
  Apply, deployed by stage 0 by digest.

### Modified Capabilities

- `stage-code`: modified "Stage 0 turns on the seed project's APIs its objects use" (Cloud Run and
  Artifact Registry); added "Stage 0 runs the console service in the seed project".
- `stage-access`: modified "Only approved runs act as a read-write identity, sign with an App's key
  or read a Gandi token" (approved `app-import` runs add versions to the console's secret); added
  "The console service reads only GitHub's client secret" and "The console's readers see states,
  never material".
- `app-key-import`: modified "The App import workflow only runs the command, named after its App"
  (five App names) and "Google's side is checked before the code is used" (the console's secret
  too); added "The console App's import keeps its client secret and drops its key".
- `object-writes`: modified "Tackler never replaces a whole policy or object" (GitHub `PUT` only to
  allowed per-item paths).
- `upstream-errors`: added "The console shows the upstream reason".

`stage-plan` keeps its requirements: the readiness rule of "Stage 2 leaves out a module whose App
isn't ready" becomes code shared with the console, and `app-console` holds the scenario that they
agree.

## Impact

New Go code for the console (logic shared with `internal/stage`'s App readiness and
`internal/appimport`'s manifest check, a thin browser layer for `GOOS=js GOARCH=wasm`) and for the
console service (standard library only); `internal/appimport` and `cmd/app-import` (the console
App); a build step for the console image in `.github/workflows/plan.yaml` and `apply.yaml`, and its
push in Apply; `tofu/0-bootstrap/` (APIs, service account, Artifact Registry repository, Cloud Run
service, secret, grants) and stage 0's stage tests; `config/gcp/org.yaml` (console readers, region
and Google client ID; `bootstrap-rw`'s seed roles for Cloud Run and Artifact Registry);
`config/github/apps/console.json`; `.github/workflows/app-import.yaml` (five names);
`tests/behaviour/object-writes/` (allowed `PUT` paths); fakes for Cloud KMS, Secret Manager and
GitHub's sign-in endpoints; `docs/design.md`, `docs/bootstrap.md`, `docs/owner-review.md`, CLAUDE.md.
loom's bootstrap page stays as it is until the console is up; pointing it at the console is a loom
change.
