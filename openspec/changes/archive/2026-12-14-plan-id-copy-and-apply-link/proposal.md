## Why

Starting Apply means finding the plan ID on the Plan run's page and typing it into Setup · Apply's
dispatch form. GitHub can't prefill a `workflow_dispatch` input from a URL, so the nearest thing is
a one-tap copy of the ID and a direct link to the Apply form beside it (tackler#120, a slice of
tackler#85).

## What Changes

- The "Stage to apply" section shows the plan ID alone in its own fenced code block (three
  backticks, nothing else inside), so github.com shows a copy button on it.
- Right after that block, the line on how to apply it links to Setup · Apply's workflow page
  (`<server>/<repository>/actions/workflows/apply.yaml`).
- The run reads its repository's address from `GITHUB_SERVER_URL` and `GITHUB_REPOSITORY` (always
  set by GitHub Actions) and stops before using any stage when either is missing or malformed.

Not in this change (stays in tackler#85): Apply's own summary, next-step text, a `::notice::`
annotation.

## Capabilities

### New Capabilities

### Modified Capabilities

- `plan-run`: the requirement "The run page shows the plan ID and how to apply it" shows the ID in
  its own code block with a link to Apply; a new requirement "The run knows its repository's
  address" checks `GITHUB_SERVER_URL` and `GITHUB_REPOSITORY`.

## Impact

`internal/stage` (settings and the "Stage to apply" text), the Plan run's behaviour tests and the
plan-id behaviour tests that read the plan ID from the run page. No workflow change: Actions sets
both variables for every step.
