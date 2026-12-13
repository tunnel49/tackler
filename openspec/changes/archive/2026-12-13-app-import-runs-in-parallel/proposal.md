## Why

Four App imports started one after another: the third was cancelled while queued, because the workflow's concurrency group keeps only one waiting run. Its one-time code was never redeemed and expired, so that App had to be created again.

## What Changes

- The App import workflow has no concurrency group: every import started runs. Imports don't clash (each its own import job and App key).

## Capabilities

### Modified Capabilities
- `app-key-import`: imports started one after another all run.

## Impact

`.github/workflows/app-import.yaml`; its workflow test.
