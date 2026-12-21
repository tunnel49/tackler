## Context

The sweep deletes branches with the workflow job's own `GITHUB_TOKEN` (`contents: write`), the
only credential that can delete a branch here (Claude sessions can't).

## Decisions

### 1. Only merged pull requests' branches, and only unchanged since the merge

A branch is deleted only when a merged pull request has it as head, from this repository, and the
branch still points at that pull request's head commit. GitHub keeps that commit under the pull
request (`refs/pull/<n>/head`) and its page offers "Restore branch", so the delete loses nothing.
A branch pushed to after its merge holds work the merge didn't take, so it is kept. Branches of
pull requests closed without merging, and branches with no pull request, are listed only: their
work may exist nowhere else, and deleting them is the owner's call (rest of tackler#124).

### 2. No operator check

The workflow runs on pushes to `main` and on a schedule, where no operator starts it. It deletes
nothing that can't be restored, and whoever can start it by hand can already delete branches
(write access). So it runs no `require-operator`; the job's token is the only permission.

### 3. Runs after every merge, not only on a schedule

Scheduled workflows have fired only now and then in tunnel49, so the sweep also runs on every
push to `main`, which every merge is. One concurrency group, `branch-sweep`, without
cancelling: a second sweep waits for the first.

### 4. A delete GitHub refuses doesn't stop the others

One branch GitHub won't delete (a rule, a race) would otherwise keep every other branch forever.
The sweep names that branch with GitHub's own message, goes on, and exits 1 at the end. Listing
branches or pull requests failing stops it before any delete.
