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

- **Settings:** `SEED_PROJECT`, `STATE_BUCKET`, `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`, and the
  run's number `GITHUB_RUN_ID` and commit `GITHUB_SHA` (both set by GitHub Actions in every job;
  checked even when nothing will be applied), checked first; each stage's `STATE_KEY_<N>_<NAME>` (e.g. `STATE_KEY_1_RESMAN`, from repository
  variable `GCP_STATE_KEY_1_RESMAN`) is checked only when the run reaches that stage.
- **A later stage needs nothing before it is reached:** its key setting, directory, state and
  `-ro` account are not used until then. While bootstrapping, stage 0 has changes and the later
  stages need not exist yet.
- **Results:** `stage`, `changes`, `modules`, `state-generation` in `GITHUB_OUTPUT`, for the stage
  to apply or empty when none. The run page has each planned stage's section, then "Stage to
  apply" with the stages not planned (the next run plans them, after it is applied), or, for
  `2-workloads`, the modules that need write access at Apply, then the plan ID with how to
  apply it (see "Seal and plan ID"); or "Nothing to apply". Only the stopping stage keeps its
  saved plan. The plan ID is shown once, on the run page, and is not an output.
- **Stops:** any stage that can't be planned fails the run, with no results, no saved plan and
  no `sealed-plan/`, even when an earlier stage was planned.

Not carried over from main: choosing stages by hand, the refresh setting, planning stages after
one with changes, read-only App tokens and the Gandi read token in Plan.

## Seal and plan ID (specs: `plan-run`, `plan-id`)

The approval of an apply is the approver starting Apply with a plan ID, after reading the plan
on the Plan run's page. The ID names exactly what was read: the saved plan, the provider
binaries that made it, the commit and the state generation.

- **What `stage plan-run` seals, and when:** only when a stage has changes, after the last stage
  is planned and before the results are written, it writes `sealed-plan/` afresh:
  `plan-meta.json` (the record: `run_id`, `head_sha`, `stage`, `state_generation`, `modules`,
  as JSON with two-space indent) and, under `<stage>/`, copies of that stage's `plan.tfplan`,
  `.terraform.lock.hcl` and every file under `.terraform/` (links followed). Nothing of an
  earlier stage. `sealed-plan/` is removed at the start of every run and on every stop, so with
  nothing to apply, or after a stop, there is none. The decision is the command's
  (`internal/stage` calling `internal/planid`), not a workflow condition.
- **Kept one day:** `.github/workflows/plan.yaml` uploads `sealed-plan/` (hidden files included)
  as the artifact `plan`, retention one day, in one step with no `if:` and
  `if-no-files-found: ignore`; it needs no extra permission.
- **The plan ID:** `<run number>-<16 hex digits>`, the digits being the start of a SHA-256 over
  the sealed files sorted by path, one line `<path>\x00<sha256 of the content>\n` each. Paths
  and contents are in it; modes and times are not. A plan ID is read as people type it: white
  space around it and upper case are forgiven; anything else is refused with a one-line message
  that says what a plan ID looks like (the value quoted and cut, so it can't start a workflow
  command).
- **`plan-id check-run`** (`cmd/plan-id`, logic in `internal/planid`), settings `PLAN_ID`,
  `GITHUB_REPOSITORY`, `GITHUB_SHA`, `GITHUB_API_URL`, `GITHUB_TOKEN`, `GITHUB_OUTPUT`: before
  Apply uses any other credential or fetches anything, reads that one run from the GitHub REST
  API with the job's token (no redirect followed, 30-second timeout) and refuses, each with its
  own message, a run that is not found, of another repository, not of `plan.yaml`, not on
  `main`, not started by a push or by hand, not finished, not successful, or at another commit
  than Apply's ("main has moved … run Setup · Plan again"). Accepted: `run=<n>` in
  `GITHUB_OUTPUT`.
- **`plan-id open <dir>`**, settings `PLAN_ID`, `GITHUB_SHA`, `GITHUB_OUTPUT`: after the run's
  artifact was fetched into `<dir>`, refuses an empty or missing directory; anything that is not
  a sealed regular file of the record's stage (a file of another stage, another file of the
  stage, a symbolic link, a directory outside the stage); files that don't hash to the ID; a
  malformed record; a record of another run or commit. Only then does it lay the stage's files
  over `tofu/<stage>/` (provider binaries executable) and write `stage`, `state-generation`,
  `modules` to `GITHUB_OUTPUT`. A refusal writes nothing, places nothing and never shows the
  record's generation or modules.
- **Correction to main:** a file outside the seal makes `open` refuse the plan; main ignored such
  files while unpacking them over its checkout.
- **How Apply wires them:** see "Apply": checkout at main; `plan-id check-run` with `PLAN_ID`
  from the input through `env:` and `permissions: actions: read`; `actions/download-artifact`
  of artifact `plan` from the run it reports into `$RUNNER_TEMP/plan`; `plan-id open` on it;
  only then the Google sign-in.

Not carried over from main: the refresh kind in the record and in what Apply learns, a record
shaped for three stages, ignoring files outside the seal, and `plan-id seal` as a separate
workflow step behind an `if:`. The choices made without the owner are listed in
`docs/owner-review.md` (Change 3).

## Apply (specs: `stage-apply`, `require-operator`)

Starting "Setup · Apply" (`.github/workflows/apply.yaml`, by hand, input `plan`, environment
`apply`) with a plan ID is the approval. The workflow decides nothing (no `if:`, no input in a
shell line, no App or DNS token, no secret); it runs the commands in this order, and a step that
fails stops the job:

1. **`require-operator`** (`cmd/require-operator`, logic in `internal/operator`), right after
   the toolchain: settings `GITHUB_TRIGGERING_ACTOR` (the person who started this attempt, so a
   re-run checks the re-runner), `GITHUB_REPOSITORY`, `GITHUB_API_URL`, `GITHUB_TOKEN` (the
   job's). A name that is not a GitHub login (a bot's) is role `none` without a request;
   otherwise one request, `GET /repos/<repo>/collaborators/<login>/permission`, read as
   `role_name` (`permission` maps maintain to write), 404 as `none`, no redirect followed,
   30-second timeout. Only `admin` and `maintain` go on; anything unreadable stops ("can't read
   the role of …"). The token is never shown.
2. **`plan-id check-run`**, the download of artifact `plan` into `$RUNNER_TEMP/plan`, and
   **`plan-id open`** on it (see "Seal and plan ID").
3. **The Google sign-in**, once, with the workload identity provider only.
4. **`stage apply "$STAGE"`**, told the stage and `PLANNED_GENERATION` by `plan-id open`'s
   outputs through `env:`, with the same repository variables as Plan.

`apply.yaml` and `plan.yaml` share `concurrency: tackler-state` (no cancelling), so a Plan and an
Apply never run at once.

`stage apply <stage>` (`internal/stage`):

- **Checks before any call**, in order: one stage argument, no flag (exit 2); the stage
  (`unknown stage`); the settings `SEED_PROJECT`, `STATE_BUCKET`, the stage's own
  `STATE_KEY_<N>_<NAME>`, `PLANNED_GENERATION` (digits) and `GITHUB_STEP_SUMMARY`, every
  problem in one message; stage 2 (below); `tofu/<stage>/plan.tfplan` present. A
  `tofu/<stage>/fresh.tfplan` is removed once the stage is known, and whatever the outcome.
- **The read-write account:** `tackler-<name>-rw@<seed>.iam.gserviceaccount.com`, by
  impersonation from the job's sign-in (`gcloud auth print-access-token
  --impersonate-service-account=<rw>`); every `gcloud` call names it, no read-only account is
  used. Google gives it only to the approver's own first attempt of `apply.yaml` (stage 0's
  `approved` mapping, not on this branch yet); any other run gets nothing, and Apply stops:
  "can't act as <rw>: only the approver's own first attempt of Setup · Apply may act as it".
  The token is masked at once and reaches OpenTofu as its only credential (`TofuEnvironment`,
  as Plan: `none` for the module and DNS tokens, the stage's encryption, no `TF_CLI_ARGS*`).
- **The state version:** the state object's generation must equal `PLANNED_GENERATION`; a
  missing object ("has no state"), an unreadable one, or another generation ("has changed since
  it was planned … run Setup · Plan again") stops before OpenTofu runs.
- **The new plan:** `tofu show -json plan.tfplan` (the approved plan), then `tofu plan
  -detailed-exitcode -out=fresh.tfplan` with refresh and lock on (no `-refresh*`, `-lock*` or
  `-target`), against the live objects, with the sealed `.terraform/` and lock as `plan-id
  open` placed them: no `tofu init`, so no provider is fetched again. Its text is never shown
  (it would print the values that differ); its stderr is. Exit 0 counts as a plan that changes
  nothing; on 2 it is read with `tofu show -json fresh.tfplan`.
- **The comparison** (`stage.ComparePlans`): the plans agree when they have the same changes
  (managed objects, by address and deposed key, whose actions are not no-op or read, or that are
  imported or moved), each with the same actions (exact order), import ID, previous address,
  the same set of changed attribute paths and the same planned value at each (or both known
  only after apply), and the same output changes. Before values and attributes neither plan
  changes don't count; `null`, `{}`, `[]` and absent are the same, so issue 35's empty `labels`
  map where the state had none doesn't stop Apply. An outside change to something the code sets
  adds a changed path to the new plan and stops it, in either direction.
- **What is shown on a difference:** nothing is applied; the run page gets
  "## Stage <S>: not applied" with a table of each differing object (or output), its action in
  each plan (`create`, `update`, `delete`, `replace`, `import`, `move`, `forget`, joined with
  `+`, or `none`) and the top-level names of the differing attributes (never a map key, never a
  value), and the message says what next: plan again if a data source or the code changed, or
  set the objects back and start Apply again with the same plan ID. Every other stop writes
  nothing to the run page.
- **Applying:** the new plan, `fresh.tfplan`, never the sealed one, with OpenTofu's lock held;
  its output is passed through. Success appends "## Stage <S>: applied". A failed apply says
  "tofu apply failed for stage <S>; the state records what was done", and to plan again.
- **Stage 2 is refused for now** before any call ("can't be applied yet"): its new plan needs
  read tokens for every module and write tokens for the changed ones, which a later change
  mints and revokes. Plan still plans and seals it.

Not carried over from main: the refresh-only drift check and its messages, the "undo them" and
"keep them" options, applying the sealed plan, the vendored shell `require-operator` action, and
giving unchanged modules no credential. The choices made without the owner are listed in
`docs/owner-review.md` (Change 4).

## Tests

- Unit tests next to the code, on exported names only (`package x_test`).
- Behaviour tests in `tests/behaviour/<command>/` run the built command with a fake `gcloud` and
  `tofu` on PATH (`internal/testsupport/fakecli`, driven by `internal/testsupport/clitest`). The
  fake records every call with its directory and environment and fails on any call a test didn't
  script (`fakecli.Rule.Dir` matches a call's working directory, e.g. `tofu/1-resman`). Each test
  names the spec scenario it covers in a `// Scenario: <name>` comment. Behaviour tests check
  outcomes (which stages were planned, with whose access, what is reported); the exact calls
  and environments are pinned by unit tests in `internal/stage`.
- `plan-id check-run`'s behaviour tests give it a fake GitHub API
  (`internal/testsupport/githubapi`, a local HTTP server that serves the runs a test sets and
  records every request). Tests make "a sealed plan" by running the built `stage plan-run` with
  the fakes and copying its `sealed-plan/` into the next run's directory with
  `clitest.Options.Prepare`; they read plan IDs from the run page and never compute a hash.
- `stage apply`'s behaviour tests make the stage directory as `plan-id open` leaves it, and the
  approved and new plans as `tofu show -json` documents (`internal/testsupport/tofuplan`);
  `require-operator`'s use the fake GitHub API's roles (`githubapi.SetRole`).
- Workflow tests in `tests/behaviour/workflows/` read the workflow files as text.
