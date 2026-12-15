# Proposal

## Why

After the import, installing the App is the next step, but its link is only in the import run's summary, so the setup jumps between GitHub Actions and the page ([tackler#146](https://github.com/tunnel49/tackler/issues/146), part of [tackler#9](https://github.com/tunnel49/tackler/issues/9)).

## What Changes

- `/setup`, after GitHub hands back the code, shows the App's install link as the step after the import.
- The signed-in page shows the sign-in App's install link while the App isn't among the organization's installed Apps.
- Links only: the service still writes nothing to GitHub.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: adds "The setup page links to installing the App" and "The signed-in page links to installing the sign-in App while it isn't installed".

## Impact

- `internal/signin` (setup and home pages), `tests/behaviour/signin`, docs/bootstrap.md, docs/design.md.
