## Why

Four App imports started one after another: the third was cancelled while queued, because the workflow's concurrency group keeps only one waiting run. Its one-time code was never redeemed and expired, so that App had to be created again.

Runs were all named "app-import", so nobody could tell which App a run was for.

## What Changes

- The workflow takes the App the code is for (a choice of the four App names) and names the run after it. If the code turns out to be for another App, that App still gets its key (the code is used) and the run stops, naming both.

- The App import workflow has no concurrency group: every import started runs. Imports don't clash (each its own import job and App key).

## Capabilities

### Modified Capabilities
- `app-key-import`: imports started one after another all run.

## Impact

`.github/workflows/app-import.yaml`; its workflow test.
