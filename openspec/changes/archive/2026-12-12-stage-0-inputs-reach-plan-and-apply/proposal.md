## Why

Plan and Apply give stage 0 only `state_keys` and `app_keys`. Its other inputs (`seed_project`,
`seed_project_number`, `state_bucket`, `kms_key_ring`, `repo_id`, `owner_id`, `org_id`,
`billing_account`) reach them from nowhere, so the first Plan of stage 0 after the bootstrap run
fails and "Plan and Apply run from GitHub" can't hold. Stages 1 and 2, planned next, will need some
of the same values (stage 2 the billing account and the bucket), so they should arrive the same way.

## What Changes

- `stage plan`, `stage plan-run` and `stage apply` give each stage the settings it declares: for
  each input of a fixed list that the stage's code declares, OpenTofu gets the value of the matching
  setting, and gets none of the list's inputs that the stage doesn't declare. The list:
  `seed_project` ← `SEED_PROJECT`, `seed_project_number` ← `SEED_PROJECT_NUMBER`,
  `state_bucket` ← `STATE_BUCKET`, `kms_key_ring` ← `KEYRING`, `org_id` ← `ORG_ID`,
  `billing_account` ← `BILLING_ACCOUNT`, `repo_id` ← `GITHUB_REPOSITORY_ID`,
  `owner_id` ← `GITHUB_REPOSITORY_OWNER_ID` (the last two set by the runner itself).
- A declared input whose setting is missing stops the command before it calls anything; a caller's
  own value for any of these inputs never reaches OpenTofu.
- The Plan workflow passes `SEED_PROJECT_NUMBER`, `ORG_ID` and `BILLING_ACCOUNT` from the
  repository variables the bootstrap program prints (`GCP_SEED_PROJECT_NUMBER`, `GCP_ORG_ID`,
  `GCP_BILLING_ACCOUNT`); Apply passes the same, as the existing scenario "Apply gets the same
  inputs as Plan" already requires.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-plan`: adds "A stage gets the settings it declares", "A stage gets no setting it doesn't
  declare", "A missing setting the stage declares stops the plan" and "A caller can't set the
  settings' inputs".
- `plan-run`: adds "Each stage reached gets the settings it declares" and "The Plan workflow passes
  the bootstrap's settings".
- `stage-apply`: adds "Apply gives the stage the settings Plan gives it".

## Impact

- `internal/stage` (settings and OpenTofu's environment), `.github/workflows/plan.yaml` and
  `apply.yaml`; behaviour tests in `tests/behaviour/stage/` and `tests/behaviour/workflows/`.
- `tofu/0-bootstrap/variables.tf`'s header comment, `docs/design.md`, `docs/bootstrap.md`,
  `CLAUDE.md`.
- Not here: stages 1 and 2 themselves; the `units` folder ID stage 1 will need is a value stage 0
  hands on (spec `stage-code`), not a setting.
