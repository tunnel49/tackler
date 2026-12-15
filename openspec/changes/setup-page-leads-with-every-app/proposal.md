# Proposal

## Why

`/setup` leads with the sign-in App's Create form, as if it were the App to make, even when the sign-in App exists and the visitor is signed in through it. Every other App is a link under it. Part of [tackler#147](https://github.com/tunnel49/tackler/issues/147) (App setup, [tackler#9](https://github.com/tunnel49/tackler/issues/9)).

## What Changes

- `GET /setup` leads with the links to each of Tackler's other Apps.
- Signed in, `/setup` shows no Create form for the sign-in App and says it is set up (signing in proves it), and sets no setup cookie.
- Not signed in, the sign-in App's Create form follows the links, under a note that it is needed only before the first sign-in.
- The page's title names Tackler's Apps, not only the sign-in App.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: modifies "The setup page offers to create the sign-in App" (only without a session) and "The setup page offers to create each of Tackler's Apps" (the links come first); adds "Signed in, the setup page offers no sign-in App".

## Impact

- `internal/signin/setup.go`; tests in `tests/behaviour/signin`; docs/bootstrap.md, docs/design.md.
- Live after the next stage 2 Plan and Apply.
