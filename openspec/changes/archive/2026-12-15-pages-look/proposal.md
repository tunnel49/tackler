# Proposal

## Why

The sign-in service's pages are plain unstyled HTML. The Create page dumps the manifest as raw JSON next to a default browser button, which is hard to read and doesn't say what will happen. Closes [tackler#144](https://github.com/tunnel49/tackler/issues/144) (App setup, [tackler#9](https://github.com/tunnel49/tackler/issues/9)).

## What Changes

- The service serves its own stylesheet at `/style.css`, with the same security headers as every other answer. Its content security policy already allows `style-src 'self'`, and no third-party asset is used.
- Every page links that stylesheet, has a heading, and fits a phone screen (viewport meta).
- The Create page summarizes the manifest (the App's name, what it is for, its permissions and its callback address), keeps the full JSON in a folded section, and makes the Create button the page's primary button.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: adds "The service serves its own stylesheet" and "The Create page summarizes the manifest".

## Impact

- `internal/signin` (page templates, a `/style.css` handler with the CSS embedded), tests in `tests/behaviour/signin`.
- Behaviour otherwise unchanged. Live after the next stage 2 Plan and Apply.
