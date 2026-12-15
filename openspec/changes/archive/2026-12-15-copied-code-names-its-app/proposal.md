# Proposal

## Why

**Setup · Import an App key** asks for the code and, separately, which App it is for. The page that gets GitHub's code already knows which App it created, so the choice is a step that can only go wrong ([tackler#143](https://github.com/tunnel49/tackler/issues/143), part of [tackler#9](https://github.com/tunnel49/tackler/issues/9)).

## What Changes

- **BREAKING** The import workflow has one input: the string copied from the setup page, `<App name>:<code>`. The `app` choice goes. A bare code, an unknown App part or a missing code part stops the run before any call.
- The run's name no longer names the App (GitHub expressions can't split the string, and the code must stay out of the run name); the import writes the App's name in the log first.
- The sign-in service's `/setup` page shows that one string to copy instead of the code alone, and no longer says to pick the App.
- A code for another App than the string names still gives that App its key and then stops naming both, as today for the chosen App.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `app-key-import`:
  - modifies "A bad code stops the import" (the string's App part and code part are checked before any call);
  - replaces "The App import workflow only runs the command, named after its App" with "The App import workflow only runs the command, started with the copied string" (one input, a run name without it);
  - modifies "A code for another App than the one chosen still gives that App its key" (the App is the one the string names).
- `web-sign-in`: modifies "GitHub's code is shown only to the browser that started the setup" (the page shows `t49-tackler-signin:<code>` to copy).

## Impact

- `.github/workflows/app-import.yaml`, `internal/appimport`, `internal/signin` (setup page).
- Tests in `tests/behaviour/app-import`, `tests/behaviour/workflows`, `tests/behaviour/signin`.
- Until [tackler#147](https://github.com/tunnel49/tackler/issues/147) lets `/setup` create every App, a code from the old App bootstrap page is entered with its App's name in front by hand (`t49-tackler-labels:<code>`); `docs/bootstrap.md` says so.
