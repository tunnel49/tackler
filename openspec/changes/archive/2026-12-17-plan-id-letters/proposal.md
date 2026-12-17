# Proposal

## Why

The plan ID that Setup · Plan shows (`<run number>-<16 hex digits>`, for example
`50034390843-0416b540afcb8297`) often starts its hex part with digits. The run number, the dash
and those digits read as a 13 to 19 digit card number, so chat tools redact it
(`[REDACTED-PAN]…`) and the approver can't copy it from there into Setup · Apply.

## What Changes

- **BREAKING** The plan ID's 16 characters after the dash are written with the letters `a` to
  `p` (one letter per hex digit, `0` → `a` … `f` → `p`) instead of hexadecimal digits, for
  example `50034390843-akbgfleakpmdichh`. The only digits left in a plan ID are the run number,
  so it never holds a run of digits long enough to pass for a card number.
- `plan-id check-run` and `plan-id open` accept the new form only and refuse the old one with
  the usual "is not a plan ID" message, which now names `<run number>-<16 letters a to p>`.
  No old plan ID is left to accept: Apply only takes a Plan run at its own commit, so every plan
  ID made before the merge stops holding when it lands.
- Upper case, and white space around the ID, stay forgiven.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `plan-id`: requirement "A plan ID is read as people type it" (the form: letters `a` to `p`
  after the dash) and requirement "Something that is not a plan ID is refused" (its message and
  cases, the old hex form among them).
- `plan-run`: requirement "The run page shows the plan ID and how to apply it" (the form shown).

## Impact

- `internal/planid` (the ID's form, how the seal's hash is written in it), `cmd/plan-id`
  messages, `internal/stage` (only through the ID it shows).
- Behaviour tests in `tests/behaviour/plan-id/` and `tests/behaviour/stage/` that match the ID.
- `docs/design.md` (the plan ID's description).
- No workflow change: `plan.yaml` and `apply.yaml` pass the ID through unchanged.
