# Proposal

## Why

Planning one stage is the smallest piece every later change builds on (the Plan run, sealing the
plan, Apply). It is also where main drifted first: its stage runner can be told to read the live
objects (`REFRESH=full` or `only`) while running as the read-only account. Plan must compare the
code with the state only, as the stage's `-ro` identity.

## What Changes

- A command `stage plan <stage>` that plans one stage (`0-bootstrap`, `1-resman`, `2-workloads`)
  as that stage's `-ro` service account, with refresh off and no state lock.
- State and plan are encrypted with the stage's own KMS key, given as the setting `STATE_KEY`.
- Plan reads the least it can: the `-ro` token and the stage's state object, nothing else. It
  creates nothing; a stage with no state yet stops Plan (its first state needs an approved run
  that reads the live objects, not built yet).
- The plan's result goes to the job outputs (`changes`, `generation`, `modules`) and the run page.
- Not carried over from main: the `REFRESH` setting and `refresh=` output, the `drift` mode and
  `IDENTITY=rw`, finding the key by listing the ring, `-ro` writing a first empty state, and the
  word "root".

## Capabilities

### New Capabilities

- `stage-plan`: planning one stage against its state only, as its read-only identity, and
  reporting the result.

### Modified Capabilities

None.

## Impact

- New Go command `cmd/stage` with its logic in `internal/stage`, standard library only.
- New test support: a fake `gcloud`/`tofu` on PATH and helpers to run built commands
  (`internal/testsupport`), and behaviour tests in `tests/behaviour/stage/`.
- No workflow yet: the Plan run that calls this command is change 2.
- Constraints from `00-kept-from-main`: service account names and the settings `STATE_BUCKET`
  and `SEED_PROJECT` are kept as they are; `KEYRING` is replaced by `STATE_KEY` for Plan.
