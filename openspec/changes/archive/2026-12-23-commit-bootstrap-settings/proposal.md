## Why

Which Google project, state bucket, key ring and sign-in provider Plan, Apply and App import use is
part of Tackler's setup, but it is kept in seven repository variables, outside the code. Tackler's
other settings are files in `config/`.

## What Changes

- `config/gcp/bootstrap.env` holds the seven values. They are not secret and don't change here: they
  are the live ones.
- Plan, Apply and App import read that file in one step before the Google sign-in, and no longer
  read the repository variables.
- The bootstrap program prints the file's lines to commit, instead of variables to set.
- `GCP_ALERT_EMAIL` stays a repository variable, since it is an address and the repository is public.

The file is Tackler's own, not one of FAST's; `docs/fast.md` says why.

## Capabilities

### New Capabilities

None.

### Modified Capabilities
- `plan-run`, `stage-apply`, `app-key-import`: the workflow takes its settings from the checked-out code.
- `bootstrap-program`: prints the settings to commit.

## Impact

The three workflows, `internal/bootstrap`, one message of `internal/appimport`, docs. No stage plans
anything new and the sign-in image stays as it is. The seven repository variables are unused afterwards
and can be deleted.
