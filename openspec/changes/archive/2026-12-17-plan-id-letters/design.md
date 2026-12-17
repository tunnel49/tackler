# Design

## Context

Chat tools redact what looks like a payment card number: 13 to 19 digits, often allowed to be
broken by dashes or spaces, sometimes only when the Luhn check passes. The plan ID
`<run number>-<16 hex digits>` has an 11-digit run number today, and its hex part starts with
digits more than a third of the time, so run number, dash and those digits often add up to
13 or more digits.

## Decisions

### Decision 1: Write the hash with the letters `a` to `p`

The 64 bits of the seal's hash stay the same; each hex digit is written as a letter, `0` → `a`
… `f` → `p`. The ID then holds no digit after the dash, whatever the hash is.

Alternatives considered:

- A letter prefix (`plan-555-…`) or another separator: the hex part alone can still hold a long
  digit run (all 16 hex digits are digits about once in 2,000 IDs, and shorter runs join the
  run number across the dash), so it only makes the redaction rarer.
- Grouping the hex (`0416-b540-…`): makes a digit-only hash look exactly like a card number.
- A base-32 or word encoding: shorter or friendlier, but a larger change for no gain; the ID is
  copied in one tap, not read.

### Decision 2: No transition for the old form

Apply takes only a Plan run at its own commit (spec `plan-id`), so a plan ID made before this
change lands can't be applied after it anyway. The old hex form is refused like any other value
that is not a plan ID, and the message names the new form.

## Risks / Trade-offs

- The run number is digits only. GitHub's run IDs are 11 digits now; a 13-digit run number
  (a run ID past 10^12) would be redacted again on its own. That is far off; if it comes, the run
  number gets the same treatment.
- The letters can by chance spell a word; harmless.
