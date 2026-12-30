## Why

Nothing warns when the bill grows. A budget made by hand would, but nobody would notice if it was deleted or changed,
and no rule of ours says what it should be.

Task: [tackler#501](https://github.com/tunnel49/tackler/issues/501).

## What Changes

- Stage 0 makes one budget for the whole billing account: $10 a month, with a mail at 50, 90 and 100% spent and at 100%
  forecast.
- The mail also goes to the alert address. Google's own choice, the billing account's administrators and users, isn't
  enough, since Cloud Identity Free has no mailboxes.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `organization-baseline`: adds the budget.
- `stage-code`: two more APIs are turned on in the seed project, `billingbudgets` and `monitoring`.

## Impact

- `tofu/0-org-setup`: the budget, a mail channel, two APIs, and the role `roles/monitoring.notificationChannelEditor` on
  the seed project for `iac-org-rw`. It already holds `roles/billing.admin` on the billing account.
- One Apply of `0-org-setup`.
- The budget stops nothing. The spend cap on Cloud Run does, and stays by hand.
