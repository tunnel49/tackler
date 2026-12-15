# Proposal

## Why

Only the sign-in App can be created from the sign-in service's `/setup` page; Tackler's other Apps still need the old bootstrap page outside tackler, whose code the owner must prefix with the App's name by hand. First slice of [tackler#147](https://github.com/tunnel49/tackler/issues/147) (part of [tackler#9](https://github.com/tunnel49/tackler/issues/9)): one page creates every App.

## What Changes

- Stage 2 gives the service every App manifest but the sign-in App's, from `config/github/apps/*.json`, in the setting `APP_MANIFESTS`.
- `GET /setup` (the sign-in App, as today) also links to `/setup?app=<name>` for each of those Apps; that page offers the named App's manifest the same way, `redirect_url` set to `/setup`.
- The App a setup is for is sealed in the setup cookie with its state, so GitHub's return shows `<that App>:<code>` and that App's install link, whatever the address says.
- The service needs `APP_MANIFESTS` to start, as it needs `SIGNIN_MANIFEST`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: modifies "The service needs its settings to start" (adds `APP_MANIFESTS`); adds "The setup page offers to create each of Tackler's Apps" and "GitHub's return names the App its setup was for".
- `signin-service`: adds "The service is given every other App's manifest".

## Impact

- `internal/signin` (settings, setup page, setup cookie), `tofu/2-workloads/signin.tf`.
- Tests in `tests/behaviour/signin` and `tests/behaviour/stages/2-workloads`.
- docs/bootstrap.md ("Creating the GitHub Apps" moves to `/setup`), docs/design.md, CLAUDE.md.
- The service picks it up at the next stage 2 Plan and Apply.
