## Why

Tackler's sign-in web page (tackler#106, first deliverable of #9, Option C of the security
review) signs the approver in with a GitHub App's user-access-token web flow. That App needs a
client ID and a client secret the service can read, kept where no state, config, GitHub or log
ever holds them. This change creates the App's manifest and the place its credentials live, and
lets the existing App import put them there. It is change 2 of 3: `signin-web-service` builds
the service, `signin-deploy` deploys it; both are proposed separately.

## What Changes

- New App manifest `config/github/apps/signin.json`: App `t49-tackler-signin`, permissions
  organization administration read and metadata read only, no events, no webhook, not public,
  callback URL `https://tackler-<seed project number>.europe-north1.run.app/callback` (Cloud
  Run's deterministic address of the service `tackler`). No Cloud KMS key: nothing signs as it.
- Stage 0 makes one Secret Manager secret, `github-app-signin`, in the seed project, and never a
  version of it. Approved `app-import` runs may add versions to it and nothing more; no other
  identity or environment gets anything on it here (the service's read comes with
  `signin-deploy`).
- "Setup · Import an App key" gets the choice `t49-tackler-signin`. For that App the import
  stores `{"client_id": …, "client_secret": …}` as a new version of `github-app-signin`; the
  conversion's private key and webhook secret are discarded, never written. Before the code is
  redeemed it also checks that the run may add a version to that secret, as it checks the App
  keys today. Every other App still gets its key imported into Cloud KMS.
- For every App, the import refuses an App that GitHub's answer shows as public, with a webhook
  URL, or with callback or redirect addresses that differ from its manifest (review finding
  M3), naming GitHub's values.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `app-key-import`:
  - MODIFIED "A code from the bootstrap page becomes the App's key in Cloud KMS" (every App but
    the sign-in App).
  - MODIFIED "Only Tackler's Apps, as their manifests define them, get a key imported" (public,
    webhook and callback/redirect checks).
  - MODIFIED "Google's side is checked before the code is used" (the keys of the Apps that have
    one, and the sign-in secret).
  - MODIFIED "The App import workflow only runs the command, named after its App" (five App
    names).
  - ADDED "The sign-in App's client ID and secret become a version of its secret".
  - ADDED "The sign-in App's private key and secrets are never shown or kept".
  - ADDED "A version the sign-in secret refuses says the code is used".
- `stage-access`:
  - MODIFIED "The plan environment can act as the read-only identities and list the keys" (no
    access to the sign-in secret).
  - MODIFIED "Only approved runs act as a read-write identity, sign with an App's key or read a
    Gandi token" (app-import adds versions to the sign-in secret, reads none).
- `stage-code`:
  - ADDED "Stage 0 makes the sign-in App's secret, never a version".

## Impact

- `config/github/apps/signin.json` (new), `.github/workflows/app-import.yaml` (one more choice),
  the App import command, `tofu/0-bootstrap/` (the secret and one grant) and their tests.
- Apply's App table is unchanged: the sign-in App has no module, key or client-id file.
- Follow-up in tunnel49/loom (not a tackler requirement): the App bootstrap page at
  `site/tackler/apps/` builds Tackler's manifests in; it needs the sign-in manifest added, in a
  loom PR, before the owner can create the App.
- Owner's order: Apply stage 0 (the secret and grant), create the App from the bootstrap page,
  run the import with `t49-tackler-signin`, install the App on the organization.
