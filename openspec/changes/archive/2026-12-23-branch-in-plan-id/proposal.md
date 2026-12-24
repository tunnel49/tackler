## Why

A Setup · Apply run is titled `Apply <plan ID>`, a run's number and a hash, so the run list doesn't
say what was applied. A run's title can't look anything up; it can only show what the run was given.

Task: [#330](https://github.com/tunnel49/tackler/issues/330), part of
[loom#374](https://github.com/tunnel49/loom/issues/374).

## What Changes

- A plan ID starts with the name of the branch the Plan run was of: `<branch>:<run>:<16 hex digits>`.
  Apply's title, unchanged, then shows the branch.
- Apply refuses a plan ID that names another branch than GitHub's record of the Plan run does, before
  it uses any credential, so the title can't mislead.
- A plan ID without a branch is refused as not a plan ID.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `plan-id`: "A plan ID is read as people type it", "Something that is not a plan ID is refused" and
  "Each way a Plan run is unacceptable is refused with its own message".
- `plan-run`: "The run page shows the plan ID and how to apply it", "The plan ID changes with
  anything sealed" and "A branch's run page says to merge first".

## Impact

- `internal/planid`, `internal/stage`. `cmd/signin` links both, so its image gets a new digest.
