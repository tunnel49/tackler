## Why

A Cloud Run service without limits can start up to 100 instances when it is flooded with calls, and each costs money.
A service made by mistake, or by hand, has those defaults. Google can refuse such a service, whoever makes it.

Task: [tackler#495](https://github.com/tunnel49/tackler/issues/495).

## What Changes

- An organization policy of our own: a Cloud Run service has one instance at most and takes ten calls at a time at most.
- It is a dry run. Google writes to the audit logs what would have been refused, and refuses nothing.

Enforcing it is a Task of its own. Google's documentation has no example for these two settings, so the dry run has to
show first that the rule reads them as meant.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `organization-baseline`: adds that a Cloud Run service without limits is reported.
- `object-writes`: stage code may also declare a custom constraint, the definition of a rule of our own. It sets no policy.

## Impact

- `tofu/0-org-setup`, two objects more. `iac-org-rw` already holds the role they need, `roles/orgpolicy.policyAdmin`.
- One Apply of `0-org-setup`. Existing services aren't touched.
- The sign-in service has no limit on calls at a time, so its next change shows up as a violation.
