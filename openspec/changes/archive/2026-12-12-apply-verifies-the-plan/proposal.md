# Proposal

## Why

Plan compares the code with the state and never looks at the live objects, so something has to
look before anything is written. Main does it with a refresh-only drift check that stops on noise
no plan would act on (IAM etags, update times, an empty map against none) and whose way out is
an option on Plan that no longer exists here. Issue 35 replaces it: in the approver's own Apply
run, Apply plans again against the live objects and applies only if that plan proposes the same
changes as the one the approver read (change request 4). Change 3 gave Apply its first two
checks (`plan-id`); nothing applies yet.

## What Changes

- New subcommand `stage apply <stage>` (`cmd/stage`, logic in `internal/stage`): applies the one
  stage the opened sealed plan is for, after `plan-id open` laid its files over the checkout.
  - It acts as the stage's read-write account (`tackler-<name>-rw`) and with no other Google
    credential. Only the approver's own first attempt of the Apply workflow can act as it; any
    other run gets nothing and stops saying so.
  - It refuses when the stage's state is not the version the plan was made against, or when it
    can't tell.
  - It makes its own plan against the live objects, from the same code and inputs, with the
    provider binaries the sealed plan carried, and goes on only when both plans propose the
    same changes: the same objects created, changed, replaced, imported, moved or deleted, the
    same attributes changed to the same planned values, the same outputs changed. Attributes
    neither plan changes do not matter, so an etag, an update time or an empty map where the
    state had none does not stop the run; a change made outside Tackler to something the code
    sets does, in either direction.
  - When the plans agree it applies its own plan, never the sealed one, holding OpenTofu's lock.
    When they differ nothing is written; the run page lists which objects, actions and attribute
    names differ, never a value, and the message says what the person can do next.
  - A failed apply says so, and that the state records what was done.
- New command `require-operator` (main's name, `cmd/require-operator`, logic in
  `internal/operator`): stops unless the person who started the run is an Admin or Maintainer of
  the repository. Main had it as a shell action; here the refusal is in a command that behaviour
  tests reach.
- New workflow `.github/workflows/apply.yaml` ("Setup · Apply", environment `apply`): started by
  hand with a plan ID; checks the operator, then the plan ID (`plan-id check-run`), fetches the
  sealed plan, opens it (`plan-id open`), and only then signs in to Google and runs
  `stage apply`. No `if:`, no inputs in shell lines, no App or Gandi token, no secret. Same
  concurrency group as Plan (`tackler-state`), so Plan and Apply never run at the same time.
- `stage`'s argument handling learns `apply`; `stage plan`'s usage scenario is adjusted.
- Test support: the fake GitHub API serves a user's role on a repository; a new
  `internal/testsupport/tofuplan` builds `tofu show -json` documents for the fake `tofu`.
- Not carried over from main: the refresh-only drift check and its messages, applying the
  sealed plan, "undo them" and "keep them", giving unchanged modules no credential.

## Non-goals

- **Stage 2's module tokens (request point 8) are a later change.** Minting a write token from
  each changed module's own App (or the Gandi write token for DNS), read access for every other
  module so the new plan can read them, and revoking every token when the run ends, are not
  built here. Until that change lands, `stage apply 2-workloads` refuses before any call, saying
  stage 2 can't be applied yet (design.md Decision 9, decided, owner to review). Stages 0 and 1
  hold no GitHub or Gandi objects and are applied fully.
- Keeping a change made outside Tackler (recording the live object in the state): deferred
  request 6. Until it exists, a mismatch is cleared by setting the object back or by planning
  again (design.md Open Questions).
- Who may act as the read-write accounts: Google decides (the `approved` mapping, stage 0's
  code, not on this branch yet). This change behaves correctly whether or not the identity is
  given.

## Capabilities

### New Capabilities
- `stage-apply`: applying one stage after its sealed plan was opened, with the plan comparison,
  and the Apply workflow. Requirements added:
  - Apply one stage with `stage apply <stage>`
  - Settings and the approved plan are checked before anything is called
  - Stage 2 is not applied yet
  - Apply uses only the stage's read-write access
  - Apply goes on only from the state version that was planned
  - Apply plans again against the live objects with the sealed providers
  - Plans that propose the same changes agree
  - Plans that propose different changes stop Apply
  - A difference is shown by name, never by value
  - Apply applies its own plan, never the sealed one
  - A failed apply says what was done
  - The state and plans are encrypted with the stage's key
  - People read "stage", never "root", in Apply's text
  - The Apply workflow only runs the commands
- `require-operator`: the check that the person who started a privileged run is an Admin or
  Maintainer of the repository. Requirements added:
  - Check the person who started the run with `require-operator`
  - Only an Admin or Maintainer may go on
  - Only the person's role is read, with the job's token
  - A role that can't be read stops the run

### Modified Capabilities
- `stage-plan`: Modified "Plan one stage with `stage plan <stage>`" (the scenario "Wrong
  arguments" no longer counts `apply` as a wrong first argument; nothing else changes).
- `plan-run`, `plan-id`: not changed. Plan's workflow already holds concurrency group
  `tackler-state`; Apply joins it.

## Impact

- Code: `internal/stage` (apply, the plan comparison), `cmd/stage` (unchanged, thin),
  `internal/operator` and `cmd/require-operator` (new), `.github/workflows/apply.yaml` (new).
  Standard library only.
- Test support: `internal/testsupport/githubapi` (roles), `internal/testsupport/tofuplan`
  (new). New behaviour tests in `tests/behaviour/stage/` (apply), `tests/behaviour/require-operator/`
  and `tests/behaviour/workflows/` (apply.yaml).
- Live: nothing applies until stage 0 grants the read-write accounts to the approver's runs;
  until then every Apply run stops at "can't act as".
- Docs: `docs/design.md` (Apply section), CLAUDE.md, README.md, `docs/owner-review.md` (Change 4).
