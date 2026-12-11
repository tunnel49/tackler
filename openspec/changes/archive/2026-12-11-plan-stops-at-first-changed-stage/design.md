# Design

## Context

Change 1 (spec `stage-plan`, archived as `2026-12-11-plan-one-stage`) built `stage plan <stage>`:
`cmd/stage` calls `stage.Main` in `internal/stage`, which checks settings, checks that `gcloud`'s
active account is the stage's `-ro` account, reads the state generation, takes an access token and
runs `tofu init/plan/show` in `tofu/<stage>/` through `internal/run`, then appends results to
`GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY`. The sign-in as `-ro` was expected to happen before the
command runs; no workflow exists yet. Behaviour tests (`tests/behaviour/stage/`) run the built
binary with the fake `gcloud` and `tofu` of `internal/testsupport/fakecli` through
`internal/testsupport/clitest`. Motivation: proposal.md, Why.

How main gets each stage's identity (read on `origin/main`, names kept here):
- The Plan job signs in once: `google-github-actions/auth` with only
  `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no service account
  (`.github/workflows/plan.yaml`, step "Sign in to Google Cloud (environment plan)"), so `gcloud`
  acts as the identity pool's principal set for the `plan` environment,
  `principalSet://iam.googleapis.com/projects/<number>/locations/global/workloadIdentityPools/github/attribute.repo_env/<repo>:plan`
  (`tofu/0-bootstrap/locals.tf`, `local.environment.plan`).
- That principal set holds `roles/iam.serviceAccountTokenCreator` on every `-ro` account
  (`tofu/0-bootstrap/access.tf`, `google_service_account_iam_member.impersonate`).
- Per stage, `cmd/root` mints the stage's token with
  `gcloud auth print-access-token --impersonate-service-account=tackler-<name>-ro@<seed>.iam.gserviceaccount.com`
  (`internal/root/root.go`, `Run`; failure: "could not act as <account>; check the bindings made
  by root 0"), reads the state generation with that token (`CLOUDSDK_AUTH_ACCESS_TOKEN`), and
  gives OpenTofu the token as `GOOGLE_OAUTH_ACCESS_TOKEN`; no provider block carries a credential
  (`docs/design.md`, "Plan, drift and apply").

Other names kept from main: environment `plan`, "Setup · Plan", concurrency group
`tackler-state`, variables `token_<module>`, `token_gandi`, output `stage`.

## Goals / Non-Goals

**Goals:**
- One command, `stage plan-run`, holds every decision of the Plan run: which stage is next, when
  to act as its account, where to stop, what is reported. Behaviour tests reach every outcome
  (which stages were planned, with whose access, what is reported); unit tests in
  `internal/stage` reach the mechanics (Decision 9).
- No later stage's account, key, state or directory is touched before the run reaches it.
- `plan.yaml` stays a thin caller with no conditions.

**Non-Goals:**
- Plan IDs, `plan-meta.json`, sealing and uploading the saved plan for Apply (a later change; the
  workflow keeps the saved plan only in the job for now).
- Apply, and anything that starts the next Plan run after Apply (Open Questions 2).
- Adopting objects into an empty state; a stage without state still stops (as in `stage-plan`).
- Deriving the module token list from `config/github/apps/` (that directory doesn't exist yet).
- Changing Google Cloud's IAM structure: the bindings main's stage 0 makes are enough.

## Decisions

### 1. The command acts as each stage's account itself (request point 8)

A run over three stages needs three identities, one after another, and must not take a later one
early.

**Chosen:** `stage plan-run` switches identity per stage, inside the binary, by naming the stage's
account in each Google call. On reaching stage `<n>-<name>` it:

1. checks `STATE_KEY_<N>_<NAME>` (stage directory upper-cased, `-` as `_`) and `tofu/<stage>/`;
2. plans the stage exactly as `stage plan` does (same code, same calls, Decisions 2 and 9), with
   `STATE_KEY` set to that stage's key: every `gcloud` call impersonates
   `tackler-<name>-ro@<SEED_PROJECT>.iam.gserviceaccount.com`, and OpenTofu gets the token minted
   that way;
3. stops there if the stage has changes, or goes on to the next stage.

Why: the identity switch is the impersonation target in a recorded `gcloud` argument, so it is
in tested code: unit tests assert the order "act as S's `-ro`, plan S, stop or go on" and that no
call before stage S names S's account (Decision 9), and behaviour tests see the outcome, each
stage planned with its own access and a later stage's access never obtained early. The workflow
has no per-stage steps and no `if:`. The command writes no credential file and never changes `gcloud`'s sign-in or
configuration; the job's own identity (the `plan` principal set) can do nothing in the stages but
mint `-ro` tokens.

**Alternative considered:** a command that only says what to do next (`stage next` printing the
next stage, or `plan-run` exiting after one stage with an output `next=<stage>`), with the
workflow calling `stage plan <stage>` per stage. Rejected: GitHub Actions has no loops, so the
workflow would need three fixed blocks gated by `if:` on the previous output, which is the
untested wiring main got wrong; the stage order (point 1, 4) would again live only in YAML.

### 2. Impersonation, as main does (change 1, Open Question 4) — decided

The owner decided: stages act as their read-only account by impersonation, as main does. The
specs say only that each stage is planned with that stage's read-only access; how is here, and
the exact calls are listed in Decision 9 and checked by unit tests.

The job signs in once, before the command runs, with `google-github-actions/auth` and
`workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}`, no `service_account` (main's step).
For stage `<n>-<name>` with account `<ro>` =
`tackler-<name>-ro@<SEED_PROJECT>.iam.gserviceaccount.com`, `stage plan` (and so each stage of
`stage plan-run`) makes, in order:

1. `gcloud auth print-access-token --impersonate-service-account=<ro>`: the stage's token, masked
   at once (`::add-mask::`). This replaces change 1's `gcloud auth list` check: the token is the
   `-ro` account's because it was minted by impersonating that account, so there is no active
   account to compare. A non-zero exit or an empty token stops with
   `can't act as <ro>; check that the job is signed in and that stage 0-bootstrap lets it impersonate <ro>`.
2. `gcloud storage objects describe gs://<bucket>/<stage>/default.tfstate --format=value(generation) --impersonate-service-account=<ro>`:
   the state read, as the `-ro` account. A flag rather than main's `CLOUDSDK_AUTH_ACCESS_TOKEN`
   so the token stays out of every other call's environment and the account is visible in the
   call; it costs one more token exchange per stage.
3. `tofu init`, `tofu plan`, `tofu show` in `tofu/<stage>/` as before, with
   `GOOGLE_OAUTH_ACCESS_TOKEN` set to the token from step 1 and every other `GOOGLE_*`,
   `CLOUDSDK_*` and `ACTIONS_ID_TOKEN_REQUEST_*` removed (unchanged from `stage-plan`), so
   OpenTofu (the `gcs` backend, `gcp_kms`, the `google` provider) can act only as `<ro>`, not as
   the job's identity. `GOOGLE_IMPERSONATE_SERVICE_ACCOUNT` is not used: it would need the job's
   credential inside OpenTofu's environment.

The `gcloud` calls keep the job's environment (that is how `gcloud` finds the job's sign-in from
`google-github-actions/auth`), minus every `STATE_KEY*` variable (Decision 3).

In the `stage-plan` delta this is a new outcome requirement, "The plan uses only the stage's
read-only access", replacing the removed "The plan runs as the stage's read-only identity" (its
scenarios are about the active account, which a MODIFIED block could not drop). The removed "Plan
reads only its own stage's state, with the key it is given" listed the exact calls; its outcome is
the added "The plan reads nothing but its own stage's state", and the calls are in Decision 9.

Order change from change 1: the token now comes before the state read (the state read needs the
impersonation to work, and a failed impersonation should say so rather than look like an
unreadable state). So the no-state and unreadable-state stops come after the token and their
scenarios only promise that no `tofu` is called.

**Alternative rejected: direct sign-in per stage** (this change's earlier draft). The command
would write a workload identity federation credential configuration for each `-ro` account and
call `gcloud auth login --cred-file=<file>` on reaching the stage, then check the active account
as change 1 does. Rejected:
- it needs new direct bindings of the `plan` principal set as `roles/iam.workloadIdentityUser`
  on each `-ro` account, a change to Google Cloud's IAM structure that main's stage 0 doesn't
  make;
- the command would hold the runner's OIDC request token (`ACTIONS_ID_TOKEN_REQUEST_TOKEN`) and
  write it into a file per stage, a credential handled in Tackler's code rather than in
  `google-github-actions/auth`.
What impersonation gives up: for the whole job, `gcloud` holds the `plan` identity, which may
mint a token for every `-ro` account; the "not before reaching the stage" rule is kept by the
command (unit tests on the recorded calls; behaviour tests on whose access each stage got), not
by what the job's credential can do.

### 3. Subcommand and settings

- `stage plan-run`, no further arguments (`usage: stage plan-run`). A subcommand of `stage`
  because it is made of `stage plan`; `stage plan <stage>` stays for single stages and tests.
  Name proposed (Open Questions 3).
- The stage list is fixed in code: `0-bootstrap`, `1-resman`, `2-workloads`. Not read from
  `tofu/` (a missing directory is a failure when reached, not a silent skip) and not from any
  setting (request point 5).
- Settings checked before any call: `SEED_PROJECT`, `STATE_BUCKET` (forms as in `stage-plan`),
  `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`. The identity provider is not a setting of the command:
  only the workflow's sign-in step uses `vars.GCP_WIF_PROVIDER`.
- Per stage, checked on reaching it: `STATE_KEY_<N>_<NAME>`, same form as `stage-plan`'s
  `STATE_KEY` (proposed names; Open Questions 1). The run never reads `STATE_KEY` from its own
  environment: it sets it per stage.
- Environment of external calls: the run removes every `STATE_KEY_*` variable and any caller
  `STATE_KEY`, then for stage S adds `STATE_KEY=<S's key>` to what the single-stage code gets.
  `gcloud` calls see no state key at all (Decision 9); `tofu` calls get only the current stage's
  key, inside `TF_ENCRYPTION`, in the environment `stage-plan` builds.

### 4. Reusing the single-stage plan

`internal/stage` is refactored so the plan of one stage is a function that returns its results
(changes, modules, generation, plan text, saved plan path) or a stop message, instead of writing
the two files. `stage plan` writes them as before; `plan-run` collects them and writes once at
the end. This keeps "a stop writes nothing" true for the run as a whole: if stage 1 fails after
stage 0 was planned, neither file is touched. Exact Go names are the implementer's.

### 5. Placeholders for module and Gandi tokens (request point 6)

The environment for every `tofu` call (`TofuEnvironment`) additionally removes every variable
named `TF_VAR_token_*`, `GANDI_*`, `GITHUB_TOKEN` and `GH_TOKEN`, then sets
`TF_VAR_token_repos`, `TF_VAR_token_labels`, `TF_VAR_token_planning` and `TF_VAR_token_gandi` to
`none`. Removing before setting means no inherited value survives, even a duplicate entry later
in the list. Set for every stage, not only `2-workloads`: OpenTofu ignores `TF_VAR_` for
variables a stage doesn't declare, and one rule is easier to test than a per-stage one. The list
is the modules with an App (`repos`, `labels`, `planning`) plus Gandi; a new module adds its name
here (and to the spec, which names the modules but not the variables). `-var` on the command line
would win over `*.auto.tfvars` too, but would change the exact `tofu` calls (Decision 9); the
stages are not to set tokens in tfvars (Risks).

### 6. Results

- `GITHUB_OUTPUT` (appended once, after the last planned stage): `stage=<S or empty>`,
  `changes=true|false`, `modules=<S's modules>`, `state-generation=<S's generation or empty>`.
  Output `stage` is the name the shared constraints give for the later `plan-id open`.
- `GITHUB_STEP_SUMMARY` (appended once): each planned stage's `## Stage <S>` section exactly as
  `stage-plan` writes it, then

  ```text
  ## Stage to apply: 1-resman

  Not planned: 2-workloads. The next Plan run plans them, after 1-resman is applied.
  ```

  with `Modules that need write access at Apply: <modules joined by ", " or none>` in place of
  the "Not planned" line when the stage is `2-workloads` (the only stage with App or Gandi
  modules), or `## Nothing to apply` / `No stage has changes.` when no stage has changes.
- Saved plans: stale `tofu/<S>/plan.tfplan` of every stage directory that exists is removed at the
  start (removing a file in a later stage's directory is not using that stage); the stopping
  stage keeps its new one; a stop removes all.

### 7. Workflow `plan.yaml`

```yaml
name: "Setup · Plan"
on:
  workflow_dispatch:
  push:
    branches: [main]
permissions:
  contents: read
  id-token: write
concurrency:
  group: tackler-state
  cancel-in-progress: false
jobs:
  plan:
    runs-on: ubuntu-latest
    timeout-minutes: 30
    environment: plan
    steps:
      - checkout (pinned, persist-credentials: false)
      - ./.github/actions/install-toolchain
      - name: Sign in to Google Cloud (environment plan)
        uses: google-github-actions/auth@<pinned>   # as on main
        with:
          workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}
      - run: go run ./cmd/stage plan-run   # env: SEED_PROJECT, STATE_BUCKET, STATE_KEY_* from vars.GCP_*
```

No `if:`, no inputs, no App or Gandi token, no secret, no `service_account` on the sign-in (the
command picks the account per stage). `gcloud` comes with the runner image. Behaviour tests read
the file as text (`tests/behaviour/workflows/`, standard library only, no YAML parser);
actionlint checks it in ci.

### 8. Test support additions

The fakes are stateless and match on argv only. With impersonation every `gcloud` call of a stage
names that stage's account or state object, so argv already tells stages apart; only `tofu plan`
and `tofu show` are the same call in every stage. `fakecli` gains, as test code with its own unit
tests:
- `Rule.Dir`: match only when the call's working directory ends with this path
  (`tofu/1-resman`).

How behaviour tests see "with whose access" without the specs naming the mechanism: the fake
`gcloud` answers `print-access-token` with a distinct token per impersonated account
(`ya29.token-<n>`) and answers no other account; a stage was planned with S's access when its
state read named S's account and every `tofu` call in its directory got S's token and no other.
A refused access is the fake failing that one call, or printing nothing.

### 9. Mechanics left to the design, covered by unit tests

The owner ruled that the specs state observable outcomes only. What follows is how those outcomes
are produced; it is not in any scenario, and each point gets unit tests next to the code in
`internal/stage` (`package stage_test`, on the exposed API, using `fakecli` where a test needs
recorded calls). Behaviour tests don't assert these call shapes; they check outcomes.

- **Calls of one stage**, for stage `<n>-<name>` with `<ro>` =
  `tackler-<name>-ro@<SEED_PROJECT>.iam.gserviceaccount.com`, exactly and in this order:
  1. `gcloud auth print-access-token --impersonate-service-account=<ro>`
  2. `gcloud storage objects describe gs://<STATE_BUCKET>/<stage>/default.tfstate --format=value(generation) --impersonate-service-account=<ro>`
  3. in `tofu/<stage>/`: `tofu init -input=false -no-color -lock=false -backend-config=bucket=<STATE_BUCKET> -backend-config=prefix=<stage>`
  4. in `tofu/<stage>/`: `tofu plan -input=false -no-color -lock=false -refresh=false -detailed-exitcode -out=plan.tfplan`
  5. in `tofu/<stage>/`, only when `tofu plan` exits 2: `tofu show -json plan.tfplan`

  No `gcloud auth list`, `auth login`, `auth activate-service-account`, `config set` or any other
  `gcloud` call; every `gcloud` call has exactly one `--impersonate-service-account=`, naming
  `<ro>`. A stop after the token makes none of the later calls; no state and an unreadable state
  stop after call 2.
- **Calls of a run**: the calls of each reached stage, one stage after the other; no call before
  stage S's first call names S's account, state object, key or directory.
- **Impersonation failure**: call 1 exiting non-zero or printing an empty token stops with
  `can't act as <ro>; check that the job is signed in and that stage 0-bootstrap lets it impersonate <ro>`.
- **Masking**: the token is masked (`::add-mask::<token>` on stdout) right after call 1, before
  anything could print it, and appears in no argument, output or summary.
- **Environment of `gcloud` calls**: the job's environment (so `CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE`
  and the rest of the sign-in from `google-github-actions/auth` reach `gcloud`), minus every
  `STATE_KEY*` variable.
- **Environment of `tofu` calls** (`TofuEnvironment`): `GOOGLE_OAUTH_ACCESS_TOKEN` = the stage's
  token; every other `GOOGLE_*`, `CLOUDSDK_*`, `ACTIONS_ID_TOKEN_REQUEST_*` and `TF_CLI_ARGS*`
  removed; `TF_ENCRYPTION` with the stage's key; every `TF_VAR_token_*`, `GANDI_*`,
  `GITHUB_TOKEN` and `GH_TOKEN` removed, then `TF_VAR_token_repos`, `TF_VAR_token_labels`,
  `TF_VAR_token_planning` and `TF_VAR_token_gandi` set to `none` once each (Decision 5); no
  `STATE_KEY*` variable.
- **Credential files**: the command writes none and changes no `gcloud` configuration.

## Risks / Trade-offs

- [The job's identity may impersonate every `-ro` account for the whole job] → the command names
  only the reached stage's account (unit tests on the recorded calls, behaviour tests on whose
  access each stage got); the job's identity has no
  access of its own in the stages, and `-ro` accounts can only read their own state. Direct
  sign-in would narrow this (Decision 2) at the cost of new IAM structure.
- [`google-github-actions/auth` writes its credential configuration into the workspace] → as on
  main; the workflow uploads nothing, and `tofu` calls never see `GOOGLE_*`/`CLOUDSDK_*`.
- [The impersonation behaviour of `gcloud storage objects describe --impersonate-service-account`
  with a federated sign-in is assumed from gcloud's docs] → main relies on the same for
  `print-access-token`; the owner checks the state read once on a real runner. Fallback: main's
  `CLOUDSDK_AUTH_ACCESS_TOKEN` for that one call.
- [A stage's `*.auto.tfvars` could set a token variable and win over `TF_VAR_`] → stage code is
  reviewed; no stage may carry tokens in files (they're ephemeral variables). Not checked here.
- [If writing `GITHUB_STEP_SUMMARY` fails after `GITHUB_OUTPUT` was written, the outputs stay]
  → as in `stage-plan`; the run still stops with exit 1, so no later step acts on them.
- [GitHub summary per step is capped at 1 MiB; three plans are written by one step] → accepted;
  a stop at the first change usually keeps it to one or two plans.
- [Fixed stage list] → adding a stage is a spec and code change, which is wanted: stage order is
  behaviour.
- [The `stage-plan` spec's Purpose still describes `gcloud` answering an active account] →
  deltas can't change a Purpose; when this change is archived, its conventions sentence is updated
  to say that the stage's read-only access can be obtained (tasks.md, last task).
- [Outcome-level scenarios leave room: a scenario says "with stage 1's read-only access", not
  which call proves it] → Decision 9 lists the calls, unit tests pin them, and Decision 8 says how
  behaviour tests observe the outcome; a behaviour test that needs a call shape takes it from here.

## Migration Plan

Nothing live changes until the owner sets `GCP_STATE_KEY_0_BOOTSTRAP`, `GCP_STATE_KEY_1_RESMAN`
and `GCP_STATE_KEY_2_WORKLOADS`. `GCP_WIF_PROVIDER` and the impersonation bindings exist already
(main's stage 0). Until then a run of `plan.yaml` stops at the first missing setting.
`plan.yaml` on this branch runs only by hand; `push` to `main` takes effect at the cut-over.
Rollback: delete `plan.yaml`; `stage plan <stage>` then still impersonates, so running it by hand
needs a sign-in that may impersonate the `-ro` account.

## Open Questions

For the owner. The design holds either way; each answer changes one setting name or one call.
(Impersonation or direct sign-in, the earlier question 3, is decided: Decision 2.)

1. **Where the three state key names are kept and what the settings are called** (new naming,
   not confirmed). Proposal: repository variables `GCP_STATE_KEY_0_BOOTSTRAP`,
   `GCP_STATE_KEY_1_RESMAN`, `GCP_STATE_KEY_2_WORKLOADS` (full key resource names, set by hand
   or by the bootstrap program), passed as `STATE_KEY_<STAGE>` to the command. Alternatives:
   short key names plus `KEYRING`; one JSON variable `GCP_STATE_KEYS` mapping stage to key; a
   committed file (rejected: kept IDs don't go in the repository). Changing it touches the
   settings in Decision 3, the workflow env and the scenarios naming `STATE_KEY_*`.
2. **Whether anything starts the next Plan run after Apply**, or the owner starts it by hand.
   This change starts nothing: the run page says the next run plans the remaining stages. If
   Apply should dispatch `plan.yaml`, that belongs to the Apply change (it needs `actions: write`).
3. **New names in this change:** subcommand `plan-run`, the summary wording ("Stage to apply",
   "Not planned", "Nothing to apply"), the impersonation failure message, and
   `tests/behaviour/workflows/`.
4. **Trigger branch.** "On a merge to main" is `push: branches: [main]`; on this branch the
   workflow runs only by hand until the cut-over. Should it also run on pushes to `spec-first`
   before then?
