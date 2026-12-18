## Why

The scenarios in `openspec/specs/` are linked to their tests only by a `// Scenario: …` comment,
so nothing checks that a test does what its scenario says (tunnel49/loom#284). Loom's spec runner
(tunnel49/loom#286) runs a spec's scenarios straight from `spec.md`. `require-operator` is
Tackler's smallest spec with its own command, so it is the first one to run that way.

## What Changes

- The `require-operator` scenarios are rewritten as short GIVEN/WHEN/THEN steps, with the values
  that matter in backticks. The behaviour doesn't change: every case the old scenarios named is
  still a step sequence in its scenario.
- Its behaviour test runs the spec itself: each step is bound to a step definition that calls the
  command's API in-process against the fake GitHub API, as before.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `require-operator`: all four requirements, scenarios rewritten as steps; no requirement text
  changes.

## Impact

- `tests/behaviour/require-operator/`: the per-scenario tests give way to step definitions run
  by the spec runner (the upstream-errors scenario stays a plain test).
- A copy of loom's spec runner as test support, standard library only.
