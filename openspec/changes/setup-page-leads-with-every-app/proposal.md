# Proposal

## Why

`/setup` leads with the sign-in App's Create form, as if it were the App to make, even when the sign-in App exists and the visitor is signed in through it. Every other App is a link under it. Part of [tackler#147](https://github.com/tunnel49/tackler/issues/147) (App setup, [tackler#9](https://github.com/tunnel49/tackler/issues/9)).

## What Changes

- `GET /setup` leads with the links to each of Tackler's other Apps.
- `/setup` shows the sign-in App's Create form only while the sign-in App isn't set up: signed in, it is (no Secret Manager read); otherwise the page reads the sign-in secret as `/signin` does, and a version means it is. Bootstrap and everyday use run the same code; the page follows the live state.
- When Secret Manager can't say, the page shows its reason and no form (never a second sign-in App by mistake).
- The page's title names Tackler's Apps, not only the sign-in App.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: modifies "The setup page offers to create the sign-in App" (only without a session) and "The setup page offers to create each of Tackler's Apps" (the links come first); adds "The setup page offers the sign-in App only while it isn't set up".

## Impact

- `internal/signin/setup.go`; tests in `tests/behaviour/signin`; docs/bootstrap.md, docs/design.md.
- Live after the next stage 2 Plan and Apply.
