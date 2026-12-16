## Why

The owner has no way to see, from one trusted place, which GitHub Apps are installed on the
organization (tackler#106, the first deliverable of #9, Option C of the security review). This
change builds the program behind that page: a small web service where only the approver signs
in with GitHub and sees the installed Apps. It is the first of three changes; the sign-in App
and its secret (`signin-app-secret`) and the deploy to Cloud Run (`signin-deploy`) follow, so
nothing here is deployed or reachable yet.

## What Changes

- A new web service, built and tested here but not deployed:
  - Every answer carries a fixed set of security headers; no page holds any script.
  - Without a session the page offers "Sign in with GitHub". Signing in uses GitHub's web flow
    for a GitHub App user access token, done on the server: random `state`, PKCE S256, one exact
    `redirect_uri`, the state kept in memory, bound to a short-lived pre-sign-in cookie, used once
    and expiring after 10 minutes. A missing, wrong, reused or expired state is refused before
    any code is exchanged.
  - After the exchange the service reads who signed in. Anyone but the approver gets 403 and
    their token is revoked at once. A refresh token is never kept.
  - The approver's token stays in the service's memory under a random session ID; the browser
    holds only a `__Host-` cookie. A session ends after 8 hours, after an idle hour, on
    sign-out and when the service stops; its token is revoked then. Nothing is written to disk.
  - Signed in, the page shows "Signed in as <login>" and the organization's installed Apps
    (slug, all or selected repositories, created date), read on the server, shown as escaped text.
  - The App's client ID and secret are read from Secret Manager at each sign-in, as the
    service's own Google identity. While the secret has no version, the page says the sign-in
    App isn't set up and names the import workflow, and GitHub is not called.
  - Each sign-in leaves one log line naming the GitHub user ID and the result. Codes, tokens,
    the state, the verifier and the secret never reach the page or the log.
- Upstream errors: the service shows GitHub's and Google's own message on the page and in its
  log, as Tackler's commands do in the run log.

## Capabilities

### New Capabilities
- `web-sign-in`: the sign-in web service: its headers, GitHub sign-in limited to the approver,
  sessions held in memory, the page of installed Apps, the sign-in App's secret read from
  Secret Manager, and its log.

### Modified Capabilities
- `upstream-errors`: adds the requirement "The sign-in service shows the upstream reason"
  (GitHub's or Google's message on the page and in the service log). The existing requirement
  is unchanged.

Requirements added by `web-sign-in`:
- Every answer carries the security headers
- No session offers the sign-in
- Signing in starts GitHub's web flow with state and PKCE
- A callback without its valid state is refused
- The code is exchanged once, with the verifier
- Only the approver gets a session
- A session lives in a `__Host-` cookie and in memory only
- A session ends after 8 hours, after an idle hour, on sign-out and at stop
- The signed-in page lists the organization's installed Apps
- The sign-in App's client ID and secret come from Secret Manager at sign-in
- A sign-in App that isn't set up stops before GitHub
- Each sign-in is logged, and no secret is
- The service needs its settings to start

## Impact

A new Go command and its logic in a new internal package, stdlib only, with unit and behaviour
tests against fakes of GitHub (web flow and API), the metadata server and Secret Manager.
Test support grows where the fakes need it (`internal/testsupport/githubapi`). No stage code,
workflow, manifest or image yet (changes 2 and 3). docs/design.md and CLAUDE.md gain the
command.
