## Why

The owner needs a web page of Tackler's own, on its own address, where he signs in with GitHub,
so that later pages can show the Apps' status (tunnel49/tackler#106, the first deliverable of
#9). The security review on #9 rules out a page on the shared `tunnel49.github.io` origin and any
token in the browser: its narrower design (Option C) is a small service on Cloud Run, with its own
origin and strict headers, a read-only sign-in App, the GitHub user token kept on the server only,
and the App's client secret in Secret Manager, never in GitHub, config or state. This change builds
exactly that and shows one trivial thing once signed in: the organization's installed Apps.

## What Changes

- **The console** (`cmd/console`, standard library only): an HTTP service for Cloud Run. Signed
  out, `/` shows "Sign in with GitHub"; signed in, "Signed in as <login>" and the organization's
  installed Apps (name, all or selected repositories, created), as text. Sign-in is GitHub's
  user-token web flow on the server with `state` and PKCE (S256) and one exact callback address;
  only the approver (`approver_github_id`) gets in, anyone else's token is revoked at once with a
  403. The token lives only in the service's memory (8 hours at most, 1 hour idle), sign-out
  revokes it, the browser gets only an `HttpOnly`, `Secure`, `SameSite=Strict` cookie, no refresh
  token is kept. Strict headers on every answer (CSP `default-src 'none'`, `frame-ancestors
  'none'`, COOP, no referrer, `nosniff`); no script at all. The client secret is read at runtime
  from Secret Manager with the service's own identity. Upstream errors show on the page and in the
  log; codes, tokens and the secret never do. Each sign-in attempt is logged with the GitHub user
  ID and its result.
- **Creating the sign-in App from the console:** `/setup` posts the sign-in App's manifest
  (`config/github/apps/signin.json`, App `t49-tackler-signin`: organization administration read
  and metadata only, no webhook, callback `https://console-<seed project number>.europe-north1.run.app/callback`)
  to GitHub and shows the one-time code GitHub sends back, with a link to Setup · Import an App
  key. No change to loom's bootstrap page.
- **The console image** (`cmd/build-console`): a reproducible OCI image (static linux/amd64
  binary, a pinned CA bundle, the sign-in App's manifest and client ID), built from the checkout
  by Plan and by Apply. Plan gives stage 0 the image's digest; Apply pushes the image to Artifact
  Registry by digest, after the plans agree and before applying.
- **Stage 0** makes the console's objects: the Cloud Run and Artifact Registry APIs, the image
  repository `tackler`, the identity `tackler-console` (reads the client secret, nothing else),
  the secret `console-github-client-secret` without a value, the Cloud Run service `console` in
  `europe-north1` (image by digest, 0 to 1 instances, short timeout), callable by anyone. The
  service is planned once the image repository is in stage 0's state, so a new setup takes two
  rounds of Plan and Apply. `tackler-bootstrap-rw` gets the roles to manage them.
- **App import** handles the sign-in App: its client secret becomes a new version of
  `console-github-client-secret` (checked before the code is used), and no private key is kept.
  For every App it now also checks the conversion's other fields against the manifest and refuses
  a public App or one with a webhook (review finding M3).
- `object-writes` allows one kind of `PUT`: pushing the console image's content by its digest to
  the container registry, which creates content that can't change.

## Capabilities

### New Capabilities

- `console-sign-in`: the console service: GitHub sign-in for the approver only, the session, the
  page, the headers, the sign-in App's creation page, reading the client secret.
- `console-image`: building the console's image reproducibly, handing its digest to Plan and
  pushing it at Apply.

### Modified Capabilities

- `app-key-import`: the sign-in App's client secret goes to Secret Manager (new requirement); the
  Google-side checks cover the secret and only the Apps with a key; the App check covers every
  field of the conversion and refuses public Apps and webhooks; the workflow offers five Apps.
- `stage-code`: stage 0 turns on two more APIs (modified) and makes the console's objects (new).
- `stage-access`: approved app-import runs also add versions to the console's secret (modified);
  the console's identity reads that secret only, anyone may call the console, and
  `tackler-bootstrap-rw` may deploy it (new).
- `stage-plan`: stage 0 is given the console image's digest once its image repository exists
  (new).
- `stage-apply`: Apply pushes the console image before applying (new); its workflow builds the
  image (modified scenario of "The Apply workflow only runs the commands").
- `plan-run`: the Plan workflow builds the console image before signing in (new).
- `object-writes`: the image push by digest is the one allowed `PUT` (modified).

## Impact

New `cmd/console`, `internal/console`, `cmd/build-console`, `internal/consoleimage`,
`config/github/apps/signin.json`, a committed CA bundle; `internal/appimport`, `internal/stage`;
`tofu/0-bootstrap/` (seed, access, variables, a new `console.tf`), `config/gcp/org.yaml`;
`.github/workflows/{plan,apply,app-import}.yaml`; the fake GitHub API (OAuth, `/user`,
installations, token revocation, App webhook config, public App lookup), a fake Google
metadata server and Secret Manager, a fake container registry; stage, workflow, app-import and
object-writes tests; `CLAUDE.md`, `docs/design.md`, `docs/bootstrap.md`, `docs/owner-review.md`.

Owner steps, in order, after the merge (each from a phone):

1. Setup · Plan runs on the merge and stops at stage 0 → Setup · Apply with its plan ID (APIs,
   repository, identity, secret, grants).
2. Setup · Plan again (run it by hand if nothing triggered it) → Setup · Apply with the new plan
   ID (the image is pushed, the service starts).
3. Open `https://console-737222645890.europe-north1.run.app/setup` → **Create** → GitHub's
   "Create GitHub App" page for the organization → Create. The console shows the code.
4. Within the hour: Actions → Setup · Import an App key → App `t49-tackler-signin`, paste the
   code → Run workflow.
5. Install the App on the organization (the link is in the run's summary), choosing "Only select
   repositories" with none selected if GitHub allows it, else all repositories (read-only either
   way).
6. Claude commits `config/github/apps/signin.client-id` from the run's summary in a PR; after the
   merge, Plan and Apply once more (the new image carries the client ID).
7. Open `https://console-737222645890.europe-north1.run.app/` → Sign in with GitHub.
