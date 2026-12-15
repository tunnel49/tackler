# Proposal

## Why

The status table marks a check that doesn't apply with the same `–` as one that can't run yet. The sign-in App keeps no private key, so its Key imported cell shows `–`, and that reads as "not imported". Refs [tackler#147](https://github.com/tunnel49/tackler/issues/147).

## What Changes

- A check that doesn't apply to an App shows `n/a`: today only the sign-in App's Key imported.
- `–` keeps one meaning: not checked yet, because an earlier check didn't pass.
- A legend under the table says what each mark means.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: "Each check's cell holds a mark" gains `n/a`, and the legend; "An App that isn't installed links to its setup and install pages" (the sign-in App's row) shows `n/a`.

## Impact

- `internal/signin` (status marks, home template, style sheet); tests in `tests/behaviour/signin`; docs/design.md.
- Live after the next stage 2 Plan and Apply.
