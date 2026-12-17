# Proposal

## Why

The plan ID that Setup · Plan shows (`<run number>-<16 hex digits>`, for example
`50034390843-0416b540afcb8297`) is often redacted by chat tools as a card number
(`[REDACTED-PAN]…`), so the approver can't copy it from there into Setup · Apply. Every
redacted ID had digits right after the dash; the one whose hex part started with a letter came
through. Card-number detectors join digit groups across a dash (or a space), as cards are
written, so the run number and the hex part's leading digits read as one 13 to 19 digit number.

## What Changes

- **BREAKING** The plan ID's separator is a colon: `<run number>:<16 hex digits>`, for example
  `50034390843:0416b540afcb8297`. The hex part is unchanged.
- `plan-id check-run` and `plan-id open` accept the new form only and refuse the dash form with
  the usual "is not a plan ID" message, which now names `<run number>:<16 hex digits>`. No old
  plan ID is left to accept: Apply only takes a Plan run at its own commit, so every plan ID made
  before the merge stops holding when it lands.
- Upper case, and white space around the ID, stay forgiven.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `plan-id`: requirement "A plan ID is read as people type it" (the colon) and requirement
  "Something that is not a plan ID is refused" (its message and cases, the dash form among them).
- `plan-run`: requirement "The run page shows the plan ID and how to apply it" (the form shown).

## Impact

- `internal/planid` (the ID's form and message).
- Behaviour tests in `tests/behaviour/plan-id/` and `tests/behaviour/stage/` that match the ID.
- `docs/design.md` (the plan ID's description).
- No workflow change: `plan.yaml` and `apply.yaml` pass the ID through `env:` unchanged.
