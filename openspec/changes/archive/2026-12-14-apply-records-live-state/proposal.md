## Why

Plan reads only the state; Apply plans again against the live objects and refuses when that
plan disagrees with the sealed one. When a live object differs from what the state holds (stage
2's Cloud Run service `tackler`: its live `template` is not the create-time value in the state),
the sealed plan shows no change, Apply's plan shows `update` of `template`, and Apply refuses.
Nothing ever brings the live values into the state, so every new Plan seals the same thing and
every Apply refuses: a loop only a hand edit of the state breaks (the rebuild's gap "A5"). The
differences were also only on the run page, not in the log, which agents and in-depth
troubleshooting read.

## What Changes

- When the plans disagree, Apply records the live objects it read in the stage's state, changing
  no live object, with the access its new plan used. It still applies nothing and exits 1; its
  message says nothing live was changed, that the state now records the live objects, and that
  the next Setup · Plan shows the change they need.
- If recording fails, the stop holds OpenTofu's own error and says the state may not have been
  updated.
- Only this path records the state: every other stop of Apply writes nothing to it.
- The differences (object, actions, attribute names; never values) go to the log as well as to
  the run page.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-apply`: modifies requirements "Plans that propose different changes stop Apply" (the
  live objects are recorded in the state) and "A difference is shown by name, never by value"
  (the log lists the differences too).

## Impact

`internal/stage/apply.go`, `internal/stage/summary.go`, their unit tests,
`tests/behaviour/stage/` (apply, credentials, untaint apply). Docs: CLAUDE.md, docs/design.md,
docs/bootstrap.md, docs/owner-review.md.
