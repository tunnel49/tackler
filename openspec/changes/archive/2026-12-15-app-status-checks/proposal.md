# Proposal

## Why

Each of Tackler's Apps shows one status: "ready", or the first thing it lacks. The row only says what is wrong, never what was checked and passed, so "ready" can't be told from a check that never ran. Each check should be its own column, with a mark for passed or failed. Part of [tackler#147](https://github.com/tunnel49/tackler/issues/147) (App setup, [tackler#9](https://github.com/tunnel49/tackler/issues/9)).

## What Changes

- The Status column of Tackler's Apps is replaced by one column per check: Created, Key imported, Installed, Right repositories, Permissions.
- Each cell holds `✓` (passed), `✗` (failed), `–` (not checked: the check doesn't apply, or an earlier one failed), or `?` followed by the upstream message when GitHub or Cloud KMS couldn't answer.
- Next step and Blocks stay: the next step is the first failed check's, as before. A row is ready when no cell holds `✗` or `?`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-sign-in`: the status requirements now speak of check columns and their marks instead of one status text.

## Impact

- `internal/signin` (status rows, the home page template); tests in `tests/behaviour/signin`; docs/design.md.
- Live after the next stage 2 Plan and Apply.
