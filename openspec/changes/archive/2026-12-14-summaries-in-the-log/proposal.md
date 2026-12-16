## Why

A run's summary (the run page, `GITHUB_STEP_SUMMARY`) is the overview; the log is what in-depth
troubleshooting reads. Agents can read a run's log through GitHub's API but not its summary
(tackler#85). Today some of what Tackler's commands report lives only on the run page: the
plans Setup · Plan shows, its plan ID and Apply link, Apply's applied, not-applied, write-access
and untainted sections, and ci's list of a maintenance pull request's blocks. Nothing may live
only on the run page.

## What Changes

- Everything Tackler's Go commands write to the run page is written to the log too, in the same
  step and before the run page: the same content, with Markdown turned into plain text lines
  (headings as text, tables as one line per row naming each column, code blocks as their lines,
  links as their text and address).
- The log copy holds exactly what the run page holds: no value, state or token that the run page
  doesn't show.
- The log copy can't be read as a workflow command by the runner.
- No workflow writes to the run page itself today, so no workflow changes.

## Capabilities

### New Capabilities

- `run-log`: adds the requirement "Everything on a run's summary is also in its log", with a
  scenario for each command family that writes a run page: the Plan run, Apply, the App import
  and ci's track.

### Modified Capabilities

None.

## Impact

`internal/stage` (plan, plan-run, apply), `internal/appimport`, `internal/citrack`, a shared
helper for the run page, their unit tests, `tests/behaviour/stage/`, `tests/behaviour/app-import/`,
`tests/behaviour/ci-track/`. Docs: CLAUDE.md, docs/owner-review.md.
