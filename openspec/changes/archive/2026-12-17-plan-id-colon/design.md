# Design

## Context

Chat tools redact what looks like a payment card number: 13 to 19 digits, which detectors let
be broken by dashes or spaces, as cards are written. The plan ID's run number has 11 digits
today; with a dash, the hex part's leading digits join it.

## Decisions

### Decision 1: A colon separates the run number from the hash

A colon is not a separator card numbers are written with, so the run number and the hash's
digits stay apart. The hash stays hexadecimal, as the seal writes it.

Alternatives considered:

- Writing the hash with the letters `a` to `p` (no digit after the separator at all): sure to
  avoid the joined digits, but every ID looks unlike the hash it stands for; the colon fixes
  what was seen, with a smaller change.
- A letter prefix (`plan-555-…`): the digits after the dash still join the run number.

### Decision 2: No transition for the dash form

Apply takes only a Plan run at its own commit (spec `plan-id`), so a plan ID made before this
change lands can't be applied after it anyway. The dash form is refused like any other value
that is not a plan ID, and the message names the colon form.

## Risks / Trade-offs

- A hash whose 16 hex digits are all digits (about once in 2,000) is 16 digits on its own and
  could still be taken for a card number if it passes the Luhn check. Rare; if seen, the letters
  form above is the next step.
- The run number is digits only: a run ID past 10^12 (13 digits) could be redacted on its own.
  GitHub's run IDs are 11 digits now.
