## Why

The security review of the sign-in service (finding M1) found that the sign-in App
`t49-tackler-signin` would be created from loom's App bootstrap page on `tunnel49.github.io`, an
origin every tunnel49 Pages site shares: any of them could rewrite the manifest before the owner
presses Create. The owner decided (2026-12-13) that the sign-in App is created from a page on the
service's own origin, which already sends strict headers and no script.

## What Changes

- **A setup page, `GET /setup`, no sign-in needed.** It shows the sign-in App's manifest as text
  and a Create form that posts it (field `manifest`) to GitHub's "new App" address for the
  organization, with a new random state. Creating an App needs no token; GitHub itself asks the
  owner to confirm.
- **The state travels in a `__Host-setup` cookie** (`HttpOnly`, `Secure`, `SameSite=Lax` since
  the return from github.com is cross-site, `Max-Age=3600`), sealed as the sign-in's state is.
- **GitHub's return, `GET /setup?code=…&state=…`**, with its state: the page shows the one-time
  code as selectable text (no script, so no copy button), the steps to import it with
  `Setup · Import an App key`, and a link to that workflow. The service never redeems the code
  and never logs it. Without its valid state: 400, code not shown.
- **A new setting `SIGNIN_MANIFEST`**: the JSON of the sign-in App's manifest. The service sets
  its `redirect_url` to `<SERVICE_URL>/setup`, and refuses to start when the setting is missing,
  isn't a JSON object, or its `callback_urls` isn't exactly `[<SERVICE_URL>/callback]`.
- **The content security policy of `/setup`** has `form-action https://github.com` instead of
  `form-action 'self'`; every other answer keeps `form-action 'self'`.
- **The "isn't set up" page of `GET /signin` links to `/setup`.**
- **A cookie of one kind doesn't stand in for the other**: a setup cookie isn't taken as a
  pre-sign-in cookie, nor the other way round.

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `web-sign-in`: adds the requirements "The service starts only with its own App's manifest",
  "The setup page offers to create the sign-in App", "GitHub's code is shown only to the browser
  that started the setup", "The setup page's form may go to GitHub only" and "A setup cookie and
  a pre-sign-in cookie don't stand in for each other"; modifies "Every answer carries the
  security headers" (points to `/setup`'s policy; the setup pages join "No page holds a
  script"), "The service needs its settings to start" (`SIGNIN_MANIFEST`) and "A sign-in App
  that isn't set up stops before GitHub" (the link to `/setup`).

## Impact

- `internal/signin` (the setup page, the setting, the policy per path), `cmd/signin` unchanged.
- `tests/behaviour/signin/`.
- Change `signin-deploy` must pass `SIGNIN_MANIFEST` (the JSON of
  `config/github/apps/signin.json`, whose `callback_urls` is `[<SERVICE_URL>/callback]`) and
  make `Setup · Import an App key` accept `t49-tackler-signin`; loom's App bootstrap page is no
  longer used for the sign-in App.
- `docs/design.md`, `CLAUDE.md`.
