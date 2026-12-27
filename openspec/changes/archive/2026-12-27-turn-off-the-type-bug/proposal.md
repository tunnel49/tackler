## Why

An issue about a fault can be a Bug or, since the field Story kind exists, a Story of the kind Bug. Two ways to say the
same thing split the work that brings Value over two types. No open issue has the type Bug any more, so it can be turned
off ([loom#912](https://github.com/tunnel49/loom/issues/912)). It isn't deleted, so closed issues keep it.

## What Changes

- The type Bug is turned off, and its description says what has taken its role.
- The descriptions of the type Task and the field Behind it no longer count Bug as a type. Task's says that a Task is a
  Change or a Chore.

## Capabilities

### Modified Capabilities
- `github-issues`: "Stage 2 plans the configured issue types and issue fields" has `Bug` turned off. "The live issue types
  and Capture kind are adopted" lets every type that is configured otherwise than it was be written to, not `Goal` alone.

## Impact

- One Apply of stage `2-github`.
- loom's conventions and setup guide change in loom.
