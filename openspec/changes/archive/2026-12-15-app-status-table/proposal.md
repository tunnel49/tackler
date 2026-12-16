# Proposal

## Why

The signed-in page lists whatever is installed on the organization, but not which of Tackler's own Apps are missing, installed on too few repositories, or behind their manifest's permissions, nor what to click to fix each. Second slice of [tackler#147](https://github.com/tunnel49/tackler/issues/147) (part of [tackler#9](https://github.com/tunnel49/tackler/issues/9)).

## What Changes

- Signed in, `GET /` shows a table of Tackler's Apps (the sign-in App, then each App of `APP_MANIFESTS`), each with its status from GitHub's side and one next step as a link:
  - not installed: create it from `/setup` (`/setup?app=<name>` for the other Apps), import its key, then install it;
  - a module App installed on selected repositories only: its installation's settings, to choose all repositories;
  - installed with other permissions than its manifest: its installation's settings, to approve the update;
  - otherwise ready.
- Read from the installed Apps the page already reads with the approver's token; no new access, and the service still writes nothing to GitHub.
- When the installed Apps couldn't be read completely, the table isn't shown (the page already says why).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: adds "The signed-in page shows a row for each of Tackler's Apps", "An App that isn't installed links to its setup and install pages", "An App on too few repositories links to its installation", "An App behind its manifest links to its installation" and "A ready App needs nothing".

## Impact

- `internal/signin` (home page), `internal/testsupport/githubapi` (installations gain their permissions), `tests/behaviour/signin`, docs/design.md, docs/bootstrap.md.
- Whether an App exists but isn't installed, and whether its key is imported, are left to slice 3 of #147 (key readiness).
