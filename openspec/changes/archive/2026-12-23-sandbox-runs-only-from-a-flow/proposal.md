## Why

Every step of Loom's factory runs in a Temporal flow. Today that is only agreed: anyone with Write in loom,
and any session, can start a step in the sandbox directly, and then no flow follows it. Task
tunnel49/tackler#388.

## What Changes

- Google Cloud accepts the sandbox's three jobs (`prepare`, `act` and `finalize`) only in a run that one of
  loom's workflows started with its own token, as a build does, or that a push to `main` started, which is
  always the step `trial`. A step that a person or a session starts fails in its first job.
- Running a step's run again is refused too, since its flow has moved on. A push's run can be run again.
- The job `build`, which starts the flows, is accepted as before, whoever started it.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `unit-projects`: adds the requirement "The sandbox's jobs sign in only from a flow's run or a push", and
  modifies "Loom's project holds the sandbox's artifact key", whose scenario stated the provider's whole
  condition.

## Impact

- `config/gcp/project-factory/folders/weave/loom.yaml`, `docs/design.md`.
- Live: an Apply of `2-project-factory` updates loom's identity provider in place. Nothing else changes.
- From then on nobody can start `sandbox.yaml` directly. A trial by hand is a re-run of the last push's run.
