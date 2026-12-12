## Context

The stage command already passes stage 0 `state_keys` and `app_keys`, found on the key ring, and
already reads a stage's code before any call (its `import` blocks). The bootstrap program prints
the repository variables (bootstrap-runs-stage-0, design.md Decision 10). Stages 1 and 2, planned
next, will read some of the same values.

## Goals / Non-Goals

**Goals:** stage 0 can be planned and applied from GitHub; a later stage gets the same values by
declaring the input, with no change to the command.

**Non-Goals:** stages 1 and 2; the `repo` and `location` inputs (they keep their defaults); values
one stage hands to the next (spec `stage-code`: through the state bucket, e.g. stage 1's `units`
folder ID).

## Decisions

### Decision 1: The stage's declarations choose, not a table per stage

A stage gets an input of the fixed table when its code declares it. Rejected: a per-stage list in
the command, which every new stage or input would have to touch, and passing every input to every
stage, which hands a stage values it has no use for. The command reads the declarations as it reads
`import` blocks; in `plan-run` only on reaching the stage, so a later stage's directory stays
unused before then.

### Decision 2: Names

The inputs keep stage 0's names; the settings keep the names Plan and Apply already use
(`SEED_PROJECT`, `STATE_BUCKET`, `KEYRING`) and add `SEED_PROJECT_NUMBER`, `ORG_ID`,
`BILLING_ACCOUNT`, from the repository variables the bootstrap program prints
(`GCP_SEED_PROJECT_NUMBER`, `GCP_ORG_ID`, `GCP_BILLING_ACCOUNT`). `repo_id` and `owner_id` come
from the runner's own `GITHUB_REPOSITORY_ID` and `GITHUB_REPOSITORY_OWNER_ID`, which a workflow
can't override, so no repository variable can point stage 0's trust at another repository.

### Decision 3: The command checks presence; the stage checks form

The command stops on a missing declared setting. The form of the new values is checked by the
stage's own input validations (stage 0's `variables.tf`), so a malformed value fails `tofu plan`
("tofu plan failed for stage …") instead of being checked twice in two places.

## Risks / Trade-offs

- [A stage declares an input that isn't in the table and has no default] → `tofu plan` fails for
  that stage, as today; adding it to the table is a spec change.
