## Context

Four places write a run page: `stage plan`/`plan-run` (each stage's plan, the stage to apply,
the plan ID and Apply's address), `stage apply` (untainted, write access, applied, not applied),
`app-import` (the imported App and what to do next) and `ci-track` (a maintenance pull
request's blocks). `plan-id` writes only `GITHUB_OUTPUT`. No workflow writes to the run page
itself.

## Decisions

### Decision 1: One writer for the run page, which writes the log copy

A single helper appends a section to the run page and writes its log copy; every command calls
it instead of appending to `GITHUB_STEP_SUMMARY` itself, so a section can't reach the page
without reaching the log. The log copy is rendered from the same Markdown, not written by hand
beside it, so the two can't drift. The log copy is written first: when the page can't be
written, the log still holds it.

Alternative: a hand-written plain-text twin per section (as Apply's differences list of
`apply-records-live-state`). Rejected: two texts per section drift. That list stays (its own
spec scenario); the not-applied section's log copy adds the table's rows to it.

### Decision 2: Markdown is rendered generically, for the forms Tackler writes

Headings become their text; a table becomes one line per row, `Column: value` joined by `; `
(empty cells left out, the separator row dropped); fenced code blocks become their lines,
indented, without the fences; code spans become their text (`\|` back to `|`); links become
`text (address)`. Other lines are kept. Only what Tackler writes needs handling, not all of
Markdown.

### Decision 3: The log copy is fenced with `::stop-commands::`

A plan's text (or an App's name) could hold a line the runner would read as a workflow command
(`::error::`, `::add-mask::`). The log copy is written between `::stop-commands::<token>` and
`::<token>::`, the token random per copy, so the runner shows it as text.

### Decision 4: The stream follows each command

`stage` writes its log copies to standard error, as its stops and Apply's differences list
(its standard output carries OpenTofu's own); `ci-track` to standard error, the only stream it
writes; `app-import` to standard output, where it already printed its report.

## Risks / Trade-offs

- The Plan run's log now holds each plan's text, as its run page does: OpenTofu's plan output,
  which masks sensitive values. Nothing the run page doesn't show reaches the log.
- Apply's differences appear twice in the log when the plans disagree (the list before the stop
  and the section's table rows).
