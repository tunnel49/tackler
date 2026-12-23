## Why

Tackler is to take over loom's repo-create and repo-setup (tackler#221) and its planning flow
(tackler#168). Most of that work is already within what Tackler's Apps hold, but not all of it,
checked against GitHub's permission data for each endpoint loom's scripts call:

- Creating a repository from `loom-template` (`POST /repos/{template}/generate`) needs Contents
  read beside Administration write; the repos App holds Administration write only.
- Reading a repository's environments, which Tackler is to manage (tackler#324), needs Actions
  read; changing them needs the Administration write it holds. Adding it now saves changing the
  live Apps by hand a second time.
- loom's planning manages the org's issue fields beside its issue types; the planning App holds
  no issue field permission.
- Plan reads each module through the readonly App with the read half of the module App's
  permissions, so the readonly App must hold every permission a module App holds. Nothing checks
  that today.

Task tackler#249.

## What Changes

- `config/github/apps/repos.json` adds `contents: read` and `actions: read`.
- `config/github/apps/planning.json` adds `issue_fields: write`.
- `config/github/apps/readonly.json` adds `contents: read`, `actions: read` and `issue_fields: read`.
- A check that every module App's permissions are on the readonly App, and that each App holds
  exactly its listed permissions.
- Not here: the organization ruleset (tackler#118) needs organization Administration write;
  which App holds it is decided on its own.

The live Apps get the new permissions before this merges (stage 2 asks each token for exactly its
manifest's permissions, so a manifest ahead of its App fails Plan). The Apps, their keys and
installations stay; no key is imported again.

## Capabilities

### New Capabilities

- `app-permissions`: what each of Tackler's GitHub Apps may do, and that the readonly App can read
  all that a module App can.

### Modified Capabilities

None.

## Impact

- `config/github/apps/{repos,planning,readonly}.json`, a new behaviour test, `docs/design.md`.
- Live: three Apps gain permissions (GitHub's App settings, then the org installation accepts the
  update). After merge, stage 2 redeploys the sign-in service with the new manifests (its
  `APP_MANIFESTS`), so its status page checks the Apps against them.
