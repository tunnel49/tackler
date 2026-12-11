# Proposal

## Why

Planning one stage is the smallest piece that the Plan run, sealing and Apply all build on, and
it is where main first drifted from its design: there, the same step can be told to read the live
objects as the read-only account, lists the key ring to find its key, and writes an empty state on
a stage's first plan. The rebuild starts here, with a Plan that compares the stage's code with its
state and nothing else.

## What Changes

- New command `stage plan <stage>` (`cmd/stage`, logic in `internal/stage`, external commands run
  through `internal/run`). It plans one stage directory `tofu/<stage>/` against that stage's
  state, as the stage's read-only identity `tackler-<name>-ro`, and with no other Google
  credential.
- The plan never reads the objects under management (`-refresh=false`, always; no option,
  setting or environment variable turns refresh on) and creates nothing (no state, no lock, no
  bucket, no object).
- Plan reads only its own stage's state object and takes the stage's state key from a setting
  (`STATE_KEY`, proposed): no key ring listing, no bucket settings read.
- The state and the saved plan are encrypted with the stage's key through OpenTofu's state
  encryption, enforced, so a run cannot fall back to plaintext.
- A stage with no state stops with a message that it first needs an approved run that reads the
  live objects (proposed; see design.md, Open Questions).
- Results for the workflow (`changes`, `modules`, `state-generation` in `GITHUB_OUTPUT`) and for
  the person (the plan text under the stage's name in the job summary). A plan without changes
  leaves no saved plan.
- Any cause that prevents a trustworthy plan stops it with an annotation naming the cause, and
  no result.
- Test support the behaviour tests need: `internal/testsupport/fakecli` (fake `gcloud` and
  `tofu` that record calls and answer as told) and `internal/testsupport/clitest` (build a
  command and run it with the fakes on PATH).
- Not carried over from main: refresh kinds, refresh-only plans, the drift mode, the key ring
  lookup, the first empty state, and the word "root".

## Capabilities

### New Capabilities
- `stage-plan`: planning one stage against its state, as its read-only identity, reading nothing
  else and creating nothing. Requirements added:
  - Plan one stage with `stage plan <stage>`
  - Settings and the stage are checked before anything is called
  - The plan runs as the stage's read-only identity
  - OpenTofu gets no other Google credential
  - The credential never shows in the log or the results
  - The plan never reads the objects Tackler manages
  - Plan reads only its own stage's state, with the key it is given
  - Plan creates and changes nothing
  - The state and the saved plan are encrypted with the stage's key
  - A stage with no state is not planned
  - The result is reported for the workflow and the person
  - A plan that can't be trusted stops with its cause and no result
  - People read "stage", never "root"

### Modified Capabilities
None (no specs exist yet).

## Impact

- New code: `cmd/stage`, `internal/stage`, `internal/run`, `internal/testsupport/fakecli`,
  `internal/testsupport/clitest`, `tests/behaviour/stage/`. Standard library only.
- New settings (environment variables): `SEED_PROJECT`, `STATE_BUCKET` (names kept from main),
  `STATE_KEY` (new, proposed, awaiting the owner); `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY`
  from the Actions runner.
- No workflow in this change: the Plan workflow (`plan.yaml`, sign-in through the identity
  provider, App tokens, sealing) comes later and calls this command.
- Docs: `docs/design.md` (Plan section), CLAUDE.md, README.md.
