## Why

Tackler is to create repositories from a template, as loom's repo-create does (tackler#221).
GitHub's `POST /repos/{template}/generate` needs Contents read beside Administration write; the
repos App holds Administration write only. Nothing checks today what each App holds, or that the
readonly App covers the module Apps. Task tackler#249.

## What Changes

- `config/github/apps/repos.json` adds `contents: read`.
- A module's read credential, a token of the readonly App, is asked for the read half of the
  module App's permissions without `contents`, so the readonly App stays as it is: planning a
  repository reads no files.
- A check that each App holds exactly its listed permissions, and that the readonly App holds
  every module App's but `contents`.

The live repos App gets the permission before this merges: a write token is asked for exactly its
manifest's permissions, so with a manifest ahead of its App the next change of a repository would
be refused.

## Capabilities

### New Capabilities

- `app-permissions`: what each of Tackler's GitHub Apps may do, and what the readonly App reads.

### Modified Capabilities

None.

## Impact

- `config/github/apps/repos.json`, `internal/stage` (`ReadHalf`), a new behaviour test,
  `docs/design.md`; `stage-apply`'s conventions name the read token without `contents`.
- Live: one App gains a permission. After the merge stage 2 redeploys the sign-in service with the
  new manifest (its `APP_MANIFESTS`).
