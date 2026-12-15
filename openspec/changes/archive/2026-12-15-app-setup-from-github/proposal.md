# Proposal

## Why

Signed in, `/setup` still leads with the sign-in App's Create form, though signing in shows that App exists, and the App status only knows which Apps are installed: an App that exists but isn't installed is offered Create again. Part of [tackler#147](https://github.com/tunnel49/tackler/issues/147) (App setup, [tackler#9](https://github.com/tunnel49/tackler/issues/9)).

## What Changes

- Signed in, the App status asks GitHub, with the signed-in user's token, whether each App that isn't installed exists (`GET /apps/<name>`), the same check for every App: one GitHub knows gets its install link only, one it doesn't its Create link only.
- Signed in, `GET /setup` redirects to `/`, where every App's status and next step are.
- Signed out, nothing changes: `/setup` is where the failed sign-in ("the sign-in App isn't set up") sends you to create the sign-in App.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: modifies "The setup page offers to create the sign-in App" (signed out only) and "An App that isn't installed links to its setup and install pages" (asks GitHub whether it exists); adds "Signed in, the setup page is the App status".

## Impact

- `internal/signin` (setup page, status rows, a GitHub lookup), the fake GitHub API (`GET /apps/{slug}`).
- Tests in `tests/behaviour/signin`; docs/design.md, docs/bootstrap.md.
- Live after the next stage 2 Plan and Apply.
- Risk: GitHub may answer 404 for a private App to a user token. Then an existing App's row offers Create; GitHub refuses a second App of the same name, so nothing is made twice.
