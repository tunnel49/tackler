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
job signed in once as environment `plan`, which may impersonate each stage's `-ro` account (the
bindings main's stage 0 makes). Every Google call for the stage acts as its `-ro` account by
impersonation; the job's sign-in itself is left as it is.

- **Settings:** `SEED_PROJECT`, `STATE_BUCKET`, `STATE_KEY` (the stage's state key, full resource
  name), `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`. All are checked before anything is called, and
  every problem is reported in one message.
- **External calls, in order:** `gcloud auth print-access-token
  --impersonate-service-account=<-ro account>` (masked at once), one `gcloud storage objects
  describe` of the stage's state object (its generation), impersonating the same account, then
  in `tofu/<stage>/` `tofu init`, `tofu plan -refresh=false -lock=false`, and `tofu show -json`
  when there are changes. Nothing else. `gcloud` gets the job's environment without any
  `STATE_KEY*` setting.
- **OpenTofu's environment:** the access token as `GOOGLE_OAUTH_ACCESS_TOKEN`, an enforced
  AES-GCM `TF_ENCRYPTION` with the stage key for state and plan; every other `GOOGLE_*`,
  `CLOUDSDK_*`, `ACTIONS_ID_TOKEN_REQUEST_*`, `TF_CLI_ARGS*`, `STATE_KEY*` and a caller's
  `TF_ENCRYPTION` are removed. Plan holds no GitHub or Gandi credential: every `TF_VAR_token_*`,
  `GANDI_*`, `GITHUB_TOKEN` and `GH_TOKEN` is removed, then `TF_VAR_token_repos`,
  `TF_VAR_token_labels`, `TF_VAR_token_planning` and `TF_VAR_token_gandi` are set to `none`.
- **Results:** `changes`, `modules` (top-level modules the plan changes) and `state-generation` in
  `GITHUB_OUTPUT`; a `## Stage <stage>` section with the plan's text on the run page. The saved
  plan is `tofu/<stage>/plan.tfplan`, kept only when there are changes.
- **Stops** (exit 1, one `::error::` line, no results, no saved plan): bad settings, unknown stage,
  the `-ro` account can't be impersonated, no state yet, a state that can't be read, OpenTofu
  failing.

What Plan never does, and why: it never reads the objects Tackler manages (refresh is always off
and nothing can turn it on), never looks the key up or reads the bucket's settings, and creates
nothing, not even a lock or a first state. A stage without state needs an approved run that
reads the live objects, which isn't built yet. The `-ro` accounts can therefore stay limited to
their own state.

Decided: each stage acts as its `-ro` account by impersonation, as main does. Proposed and
awaiting the owner: the state key settings and the repository variables behind them, and the
no-state stop (`openspec/changes/archive/*-plan-one-stage/design.md` and
`*-plan-stops-at-first-changed-stage/design.md`, Open Questions).

## Plan run (spec: `plan-run`)

`stage plan-run` is the whole Plan run: it plans `0-bootstrap`, `1-resman`, `2-workloads` in
that order, each exactly as `stage plan` does, and stops at the first stage with changes. So at
most one stage is reported to apply, and a later stage is planned only against an earlier one
that is already applied. Every decision (which stage is next, where to stop, what is reported)
is in the command, where behaviour tests reach it; `.github/workflows/plan.yaml` ("Setup · Plan",
by hand or on a push to `main`, environment `plan`, concurrency group `tackler-state`) only signs
in once and runs it, with no inputs and no conditions.

- **Settings:** `SEED_PROJECT`, `STATE_BUCKET`, `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`, checked
  first; each stage's `STATE_KEY_<N>_<NAME>` (e.g. `STATE_KEY_1_RESMAN`, from repository
  variable `GCP_STATE_KEY_1_RESMAN`) is checked only when the run reaches that stage.
- **A later stage needs nothing before it is reached:** its key setting, directory, state and
  `-ro` account are not used until then. While bootstrapping, stage 0 has changes and the later
  stages need not exist yet.
- **Results:** `stage`, `changes`, `modules`, `state-generation` in `GITHUB_OUTPUT`, for the stage
  to apply or empty when none. The run page has each planned stage's section, then "Stage to
  apply" with the stages not planned (the next run plans them, after it is applied), or, for
  `2-workloads`, the modules that need write access at Apply; or "Nothing to apply". Only the
  stopping stage keeps its saved plan.
- **Stops:** any stage that can't be planned fails the run, with no results and no saved plan,
  even when an earlier stage was planned.

Not carried over from main: choosing stages by hand, the refresh setting, planning stages after
one with changes, read-only App tokens and the Gandi read token in Plan.

## Tests

- Unit tests next to the code, on exported names only (`package x_test`).
- Behaviour tests in `tests/behaviour/<command>/` run the built command with a fake `gcloud` and
  `tofu` on PATH (`internal/testsupport/fakecli`, driven by `internal/testsupport/clitest`). The
  fake records every call with its directory and environment and fails on any call a test didn't
  script (`fakecli.Rule.Dir` matches a call's working directory, e.g. `tofu/1-resman`). Each test
  names the spec scenario it covers in a `// Scenario: <name>` comment. Behaviour tests check
  outcomes (which stages were planned, with whose access, what is reported); the exact calls
  and environments are pinned by unit tests in `internal/stage`.
- Workflow tests in `tests/behaviour/workflows/` read the workflow files as text.
