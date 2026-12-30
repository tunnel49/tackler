## Why

loom has merged through GitHub's merge queue since 2026-12-24, and allows auto-merge. In the other repositories
somebody has to come back after each approval to merge, and two pull requests that are each green can break `main`
together, since nothing tests them with each other.

Task: [tackler#507](https://github.com/tunnel49/tackler/issues/507), part of
[loom#560](https://github.com/tunnel49/loom/issues/560).

## What Changes

- `main` of tackler, temple, weave, dialekt, loom-e2e, starling and samples gets loom's merge queue. starling and samples get a
  ruleset `main` for it, with no required check.
- Those repositories allow auto-merge. A pull request still needs its approval, its checks and resolved threads, and
  nothing merges by itself unless someone turned auto-merge on for it.
- loom-e2e's settings join the configuration, with the values the others have.
- In tackler's queue Plan runs again, on the commit that becomes `main`, and Apply takes that plan. It holds every pull
  request merged before it, so after several merges only the last one's plan is applied. The comment on the pull request
  then shows it.
- tackler's branches no longer have to hold the latest `main` before a merge, since the queue tests with it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `github-rulesets`: modifies "Stage 2 manages the rulesets in its configuration" and "Live rulesets are imported and
  set to their configuration".
- `plan-id`: modifies "Each way a Plan run is unacceptable is refused with its own message".
- `plan-run`: modifies "The Plan workflow only runs the command, before a merge or by hand" and "The plan is shown on the
  pull request".
- `state-maintenance`: modifies "A maintenance pull request passes without the build and acceptance tests".
- `pull-request-description`: modifies "Every pull request's title and description are checked by Loom's check".
- `github-repo-settings`: replaces "Repositories have no wiki and every merge method, and only loom has auto-merge", and
  adds loom-e2e to the requirements that list the repositories.

## Impact

`config/github/`, tackler's workflows, `internal/planid`, their tests and `docs/`. Needs an Apply of `2-github`. Before it, the required checks of temple, weave,
dialekt and loom-e2e have to answer the event `merge_group`, or nothing gets through their queue. After it, GitHub
refuses a direct merge in these repositories: a pull request is put in the queue with the button on its page, with
auto-merge or with `PUT …/pulls/{number}/merge-async`. To turn a queue off again, take `merge_queue` out and apply.
