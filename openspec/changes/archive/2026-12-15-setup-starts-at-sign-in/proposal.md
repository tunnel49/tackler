# Proposal

## Why

The deployed `/setup` still offers, to anyone who opens it signed out, to create the sign-in App, even though it exists. What decides whether the sign-in App is missing is a failed sign-in, the same as GitHub's answer decides it for every other App. Part of [tackler#147](https://github.com/tunnel49/tackler/issues/147) (App setup, [tackler#9](https://github.com/tunnel49/tackler/issues/9)).

## What Changes

- `GET /setup` with neither `code` nor `app` redirects to `/`, signed in or not. `/` offers the sign-in, and signed in it shows every App's status.
- The sign-in App's Create form moves to `/setup?app=<its name>`, like every other App's. The failed sign-in ("the sign-in App isn't set up") links there, and so does the sign-in App's "create it" in the status table.
- The Create form no longer lists the other Apps underneath. The status table is where each App's next step is.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: the sign-in App's setup page is `/setup?app=<name>`; plain `/setup` leads to `/`; the Create page lists no other Apps. Replaces "Signed in, the setup page is the App status".

## Impact

- `internal/signin` (setup routing, the not-set-up page, status links, the Create page), tests in `tests/behaviour/signin`, docs/design.md, docs/bootstrap.md.
- Live after the next stage 2 Plan and Apply.
