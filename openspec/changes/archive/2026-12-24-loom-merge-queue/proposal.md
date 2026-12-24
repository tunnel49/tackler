## Why

Each merge on loom moves `main` under the other open pull requests, and then branches are updated and ci runs
again for each of them. GitHub's merge queue takes that over: an approved pull request is tested once more,
together with the latest `main` and what is ahead of it, and merged in turn
([loom#560](https://github.com/tunnel49/loom/issues/560)). loom's checks already answer the queue
([loom PR 580](https://github.com/tunnel49/loom/pull/580)).

Task: [tackler#392](https://github.com/tunnel49/tackler/issues/392).

## What Changes

- `config/github/rulesets.yaml` can give a ruleset a `merge_queue`, and loom's `loom-main` gets one: squash merges,
  every queued pull request passes the required checks itself, up to five are tested at the same time, none waits
  for others to join, and checks that take more than 30 minutes count as failed.

The other repositories' rulesets don't change. On loom, `PUT …/pulls/{number}/merge` stops working after the
Apply: a pull request is put in the queue with the button on its page or with `PUT …/pulls/{number}/merge-async`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-rulesets`: modifies "Stage 2 manages the rulesets in its configuration" and "Live rulesets are imported and
  set to their configuration".

## Impact

`config/github/rulesets.yaml`, the `repos` module, their tests and `docs/design.md`. It needs the provider's
`merge_queue` (change `ruleset-merge-queue`) and an Apply of `2-github`, whose plan shows one ruleset to update in
place. To turn the queue off again, take `merge_queue` out of the configuration and apply.
