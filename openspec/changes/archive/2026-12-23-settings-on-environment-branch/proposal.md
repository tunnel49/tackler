## Why

Which Google project, state bucket, key ring and sign-in provider Plan, Apply and App import use is one
organization's own setup. It is kept in seven repository variables, which have no review and no history.
In the code it would tie Tackler to one organization.

## What Changes

- The branch `environment` holds only this organization's settings, no code. It has `main`'s
  protection. Its `bootstrap.env` has the seven values, the same as today's variables; none is secret.
- Plan, Apply and App import check that branch out before the Google sign-in and read the file from it.
  They no longer read the seven variables. The code names only the branch.
- A change on the branch starts no Plan. Apply makes its own plan and stops when it differs from the
  approved one, so a plan ID doesn't cover the branch.
- The bootstrap program prints the file's lines to commit, instead of variables to set.
- `GCP_ALERT_EMAIL` stays a repository variable.

FAST writes these values into the workflow files it generates; `docs/fast.md` says why Tackler doesn't.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `plan-run`, `stage-apply`, `app-key-import`: the workflow takes its settings from the branch `environment`.
- `bootstrap-program`: prints the settings to commit.

## Impact

The three workflows, `internal/bootstrap`, one message of `internal/appimport`, docs. The branch has to
hold the file before this is merged. No stage plans anything new and the sign-in image stays as it is.
The seven repository variables are unused afterwards and can be deleted.
