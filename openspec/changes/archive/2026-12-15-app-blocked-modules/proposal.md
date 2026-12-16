# Proposal

## Why

The App status says what each App lacks, but not what that costs: which of stage 2's modules Plan leaves out until the App is ready. Slice 4, the last, of [tackler#147](https://github.com/tunnel49/tackler/issues/147) (App setup, [tackler#9](https://github.com/tunnel49/tackler/issues/9)).

## What Changes

- Each row of an App that isn't ready names the stage 2 modules it blocks, by the rule Plan uses: a module needs its own App and the read-only App. The read-only App blocks every module, and a module App blocks its own module.
- A ready App, and the sign-in App, block nothing.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: adds "A row that isn't ready names the modules it blocks".

## Impact

- `internal/stage`: `BlockedBy(role)`, which is Plan's rule and the one source for it. `internal/signin` uses it, with the role taken from the App's key label in `APP_KEYS` (`app-<role>`).
- Tests in `tests/behaviour/signin` and `internal/stage`; docs/design.md.
- Live after the next stage 2 Plan and Apply.
