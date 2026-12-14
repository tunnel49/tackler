## Why

Stage 0's first Apply with the sign-in deploy failed on the organization policy for
`iam.disableCrossProjectServiceAccountUsage`: Google answered `Error 404: Requested entity was
not found` when the policy was created on the organization. Google already enforces this
constraint by default (it is one of the automatically enforced, managed legacy constraints), so
the explicit policy added nothing but a failing call, and it keeps stage 0 from applying.

## What Changes

- Stage 0 no longer sets a policy for `iam.disableCrossProjectServiceAccountUsage`; the rule is
  left to Google's default, which enforces it.
- The scenario "A service account is used only in its own project" now checks that stage 0 plans
  no policy for that constraint (so no policy lifts Google's default either).

## Capabilities

### Modified Capabilities

- `organization-baseline`: the cross-project service account rule comes from Google's default,
  not a policy of stage 0's.

## Impact

`config/gcp/org.yaml` loses one line; the stage test changes; docs/owner-review.md notes it.
