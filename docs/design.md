# tackler — design

How the rebuild fits together. Behaviour is specified in `openspec/specs/`; this file explains
the shape and the reasons and points at the specs instead of repeating them. It grows with each
change.

## Stages

The setup is split into numbered stages, `tofu/<n>-<name>/` (`0-bootstrap`, `1-resman`,
`2-workloads`). Each has its own state, `gs://<bucket>/<stage>/default.tfstate`, its own state
key in Cloud KMS, and its own read-only and read-write service accounts,
`tackler-<name>-ro` and `tackler-<name>-rw` in the seed project.

## Plan (spec: `stage-plan`)

`stage plan <stage>` (`cmd/stage`, logic in `internal/stage`) shows what a stage's code would
change compared with the stage's state as last applied. It is run from the repository root, in a
job signed in as the stage's `-ro` account.

- **Settings:** `SEED_PROJECT`, `STATE_BUCKET`, `STATE_KEY` (the stage's state key, full resource
  name), `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`. All are checked before anything is called, and
  every problem is reported in one message.
- **External calls, in order:** `gcloud auth list` (must be the stage's `-ro` account), one
  `gcloud storage objects describe` of the stage's state object (its generation), `gcloud auth
  print-access-token` (masked at once), then in `tofu/<stage>/` `tofu init`, `tofu plan
  -refresh=false -lock=false`, and `tofu show -json` when there are changes. Nothing else.
- **OpenTofu's environment:** the access token as `GOOGLE_OAUTH_ACCESS_TOKEN`, an enforced
  AES-GCM `TF_ENCRYPTION` with the stage key for state and plan; every other `GOOGLE_*`,
  `CLOUDSDK_*`, `ACTIONS_ID_TOKEN_REQUEST_*`, `TF_CLI_ARGS*` and a caller's `TF_ENCRYPTION` are
  removed.
- **Results:** `changes`, `modules` (top-level modules the plan changes) and `state-generation` in
  `GITHUB_OUTPUT`; a `## Stage <stage>` section with the plan's text on the run page. The saved
  plan is `tofu/<stage>/plan.tfplan`, kept only when there are changes.
- **Stops** (exit 1, one `::error::` line, no results, no saved plan): bad settings, unknown stage,
  another identity, an identity that can't be used, no state yet, a state that can't be read,
  OpenTofu failing.

What Plan never does, and why: it never reads the objects Tackler manages (refresh is always off
and nothing can turn it on), never looks the key up or reads the bucket's settings, and creates
nothing, not even a lock or a first state. A stage without state needs an approved run that
reads the live objects, which isn't built yet. The `-ro` accounts can therefore stay limited to
their own state.

Proposed and awaiting the owner: the `STATE_KEY` setting and the repository variables behind it,
the no-state stop, and signing in as `-ro` directly rather than impersonating it
(`openspec/changes/archive/*-plan-one-stage/design.md`, Open Questions).

## Tests

- Unit tests next to the code, on exported names only (`package x_test`).
- Behaviour tests in `tests/behaviour/<command>/` run the built command with a fake `gcloud` and
  `tofu` on PATH (`internal/testsupport/fakecli`, driven by `internal/testsupport/clitest`). The
  fake records every call with its directory and environment and fails on any call a test didn't
  script. Each test names the spec scenario it covers in a `// Scenario: <name>` comment.
