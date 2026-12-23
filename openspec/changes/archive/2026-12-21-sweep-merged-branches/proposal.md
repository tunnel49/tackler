## Why

tackler has about a hundred branches besides `main` (tackler#124). Almost all are head branches of
pull requests merged before "Automatically delete head branches" was turned on (tackler#125), so
GitHub never deleted them, and nobody should delete them by hand. Claude sessions can't delete
branches at all. A merged pull request's branch can always be brought back from the pull
request's page ("Restore branch"), so deleting it loses nothing.

## What Changes

- A new command `sweep-branches` deletes the head branch of every merged pull request whose
  branch hasn't changed since the merge, unless the branch is protected, is the default branch,
  or belongs to an open pull request (as its head or its base). Every other branch is kept and
  listed on the run page with the reason it was kept (closed without merging, no pull request,
  changed since the merge, protected, open pull request). It deletes nothing else.
- A new workflow, Setup · Sweep merged branches, runs it after every push to `main` (each merge),
  once a day, and when started by hand. Its job alone has `contents: write`.
- Branches of pull requests closed without merging, and branches with no pull request, are only
  listed for now (the rest of tackler#124).

## Capabilities

### New Capabilities
- `branch-sweep`: the command `sweep-branches` and its workflow: which branches it deletes,
  which it keeps and why, its settings check and GitHub's own errors.

### Modified Capabilities
(none)

## Impact

- New `cmd/sweep-branches` with its logic in `internal/`, new `.github/workflows/sweep-branches.yaml`.
- The fake GitHub API learns branches, pull requests and branch deletion.
- `docs/design.md` and `CLAUDE.md` (commands, workflows, fake GitHub API).
