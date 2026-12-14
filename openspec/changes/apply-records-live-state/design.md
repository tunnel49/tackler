## Context

Apply's new plan reads the live objects; when it disagrees with the sealed plan, Apply refuses.
The values it read were thrown away, so the state kept what it held and the next Plan sealed
the same plan again (proposal).

## Decisions

### Decision 1: A refresh-only apply, run only when the plans disagree

Apply runs `tofu apply -refresh-only -auto-approve -input=false -no-color` in the stage
directory after the comparison finds a difference, with the same environment as the new plan:
the stage's read-write Google access (which writes the state), the encryption configuration,
and for stage 2 the modules' read credentials (no write token is made). A refresh-only apply
writes only the state, holding OpenTofu's state lock, and changes no live object.

Alternatives: saving the new plan with `-refresh-only` and applying that (one more plan of
every live object, for the same result); refreshing before every new plan (would write the state
even when the plans agree, or on stops that must write nothing).

The refresh runs after the comparison and before the run page is written, so the run page and
the message say whether it worked. Its standard output is discarded: OpenTofu prints the
objects that changed outside it, with their values, and the outputs. On failure the stop holds
its standard error (spec `upstream-errors`).

### Decision 2: No separate approval for the refresh

The approver started this Apply; the refresh records only what the live objects already are,
and the change they need is shown by the next Plan and applied only with its plan ID. A second
approval would bring back the loop. Listed in docs/owner-review.md.

### Decision 3: The differences in the log

Before the `::error::` line, Apply writes one plain line per difference to standard error: the
object (or output), its action in each plan and the names of the attributes that differ, as on
the run page; never a value.
