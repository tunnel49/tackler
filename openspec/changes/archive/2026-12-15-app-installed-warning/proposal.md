# Proposal

## Why

"Right repositories" isn't a check of its own: an App installed on too few repositories is installed, just not well enough. It belongs under Installed, as a warning rather than a failure. Refs [tackler#147](https://github.com/tunnel49/tackler/issues/147).

## What Changes

- The Right repositories column goes away.
- Installed is `✓` when the App is installed on the repositories it needs, and `✗` when it isn't installed.
- It is `⚠` (a warning) when a module App is installed on selected repositories only. The row still links to its installation's settings.
- `⚠` is a new mark: the check passed with a warning. A row with `⚠` but no `✗` or `?` is ready. The legend explains it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: the row's columns, the repositories check (now `⚠` under Installed), and the marks with their legend.

## Impact

- `internal/signin` (status marks, home template, style sheet); tests in `tests/behaviour/signin`; docs/design.md, docs/bootstrap.md, CLAUDE.md.
