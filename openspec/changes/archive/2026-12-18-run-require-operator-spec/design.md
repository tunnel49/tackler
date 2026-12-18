## Context

The spec runner lives in loom's `internal/specrun` (tunnel49/loom#286), which Tackler's module
can't import.

## Decisions

### Decision 1: Copy the runner into Tackler's test support

The runner is copied from loom (at the commit of tunnel49/loom#286) into Tackler's test support,
with loom's `spec-runner` spec as test data and the self-run test that runs it, so the copy is
checked the same way as the original.

- Alternative: a shared Go module for the runner, imported by both repositories. Not now: it
  needs a released module and a dependency, and Tackler's tools are standard library only. The
  runner is about 150 lines; when it stabilises it can move to its own module (a later rewrite).
- Risk: the two copies drift. The copy names its source commit; changes to the runner are made in
  loom first and copied over.

### Decision 2: One step sequence per case

The runner has no scenario outlines, so a scenario with several cases lists each case's
GIVEN/WHEN/THEN in turn. A WHEN step runs a fresh check against a fresh fake GitHub API, with
whatever the GIVEN steps before it set.
