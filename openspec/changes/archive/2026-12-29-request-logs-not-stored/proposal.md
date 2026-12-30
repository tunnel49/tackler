## Why

Google Cloud keeps a log line for each call to a Cloud Run service and charges for storing it. The number of calls is
decided by whoever calls, so the cost has no limit. Nothing of ours reads these lines.

Task: [tackler#494](https://github.com/tunnel49/tackler/issues/494).

## What Changes

- The seed project, the only one with a service, stops storing Cloud Run's request logs.
- What a service writes itself is still kept.

A unit's project gets the same with its first service. None has one today.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `organization-baseline`: adds that calls to a service leave no stored request log.

## Impact

- `tofu/0-org-setup`, one object more. `iac-org-rw` already holds the role it needs, `roles/logging.admin`.
- One Apply of `0-org-setup`.
