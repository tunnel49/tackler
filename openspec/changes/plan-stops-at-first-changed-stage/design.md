# Design

## Context

Change 1 (spec `stage-plan`, archived as `2026-12-11-plan-one-stage`) built `stage plan <stage>`:
`cmd/stage` calls `stage.Main` in `internal/stage`, which checks settings, checks that `gcloud`'s
active account is the stage's `-ro` account, reads the state generation, takes an access token and
runs `tofu init/plan/show` in `tofu/<stage>/` through `internal/run`, then appends results to
`GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY`. The sign-in as `-ro` is expected to have happened
before the command runs; no workflow exists yet. Behaviour tests (`tests/behaviour/stage/`) run
the built binary with the fake `gcloud` and `tofu` of `internal/testsupport/fakecli` through
`internal/testsupport/clitest`. Motivation: proposal.md, Why. Kept names and objects:
`00-kept-from-main.md` (service accounts `tackler-<name>-ro`, `GCP_WIF_PROVIDER`, environment
`plan`, "Setup · Plan", concurrency group `tackler-state`, variables `token_<module>`,
`token_gandi`, output `stage`).

## Goals / Non-Goals

**Goals:**
- One command, `stage plan-run`, holds every decision of the Plan run: which stage is next, when
  to become its identity, where to stop, what is reported. Behaviour tests reach all of it.
- No later stage's identity, key, state or directory is touched before the run reaches it.
- `plan.yaml` stays a thin caller with no conditions.

**Non-Goals:**
- Plan IDs, `plan-meta.json`, sealing and uploading the saved plan for Apply (a later change; the
  workflow keeps the saved plan only in the job for now).
- Apply, and anything that starts the next Plan run after Apply (Open Questions 2).
- Adopting objects into an empty state; a stage without state still stops (as in `stage-plan`).
- Deriving the module token list from `config/github/apps/` (that directory doesn't exist yet).

## Decisions

### 1. The command becomes each stage's identity itself (request point 8)

`stage-plan` requires `gcloud` to be signed in as the stage's `-ro` before it runs. A run over
three stages needs three identities, one after another, and must not take a later one early.

**Chosen:** `stage plan-run` signs in per stage, inside the binary. On reaching stage
`<n>-<name>` it:

1. checks `STATE_KEY_<N>_<NAME>` (stage directory upper-cased, `-` as `_`) and `tofu/<stage>/`;
2. writes a workload identity federation credential configuration (JSON, below) for
   `tackler-<name>-ro@<SEED_PROJECT>.iam.gserviceaccount.com` to a new file in a private
   (0700) directory under the system temp directory, mode 0600;
3. calls `gcloud auth login --cred-file=<file> --quiet`, which makes that account `gcloud`'s
   active account;
4. plans the stage exactly as `stage plan` does (same code, same calls), with `STATE_KEY` set to
   that stage's key;
5. removes the file (and the directory at exit, on every path).

The credential configuration is what `google-github-actions/auth` writes for the same provider
and account, so `gcloud` exchanges the runner's OIDC token for the `-ro` account's token only
when that stage is reached:

```json
{
  "type": "external_account",
  "audience": "//iam.googleapis.com/<WIF_PROVIDER>",
  "subject_token_type": "urn:ietf:params:oauth:token-type:jwt",
  "token_url": "https://sts.googleapis.com/v1/token",
  "service_account_impersonation_url": "https://iamcredentials.googleapis.com/v1/projects/-/serviceAccounts/<account>:generateAccessToken",
  "credential_source": {
    "url": "<ACTIONS_ID_TOKEN_REQUEST_URL>&audience=<url-escaped https://iam.googleapis.com/<WIF_PROVIDER>>",
    "headers": { "Authorization": "Bearer <ACTIONS_ID_TOKEN_REQUEST_TOKEN>" },
    "format": { "type": "json", "subject_token_field_name": "value" }
  }
}
```

Why: every step is a file the command writes or a `gcloud` call, so the fakes record all of it
and behaviour tests can assert the order "sign in for S, plan S, stop or go on". The workflow has
no per-stage steps and no `if:`. The job holds no Google credential until the command signs in,
and only ever the identity of the stage it is planning.

**Alternative considered:** a command that only says what to do next (`stage next` printing the
next stage, or `plan-run` exiting after one stage with an output `next=<stage>`), with the
workflow doing the sign-in (`google-github-actions/auth`) and calling `stage plan <stage>`
per stage. Rejected: GitHub Actions has no loops, so the workflow would need three fixed blocks
gated by `if:` on the previous output, which is the untested wiring main got wrong; the sign-in
order (point 1, 4) would again live only in YAML.

### 2. Direct sign-in as `-ro`, with impersonation kept possible (change 1, Open Question 4)

The credential configuration above is the "sign in as `-ro` directly" of change 1: the identity
provider's principal for the `plan` environment may act as each `-ro` account
(`roles/iam.workloadIdentityUser`), and nothing broader is in the job. If the owner chooses
main's impersonation instead (sign in once as a `plan` identity, impersonate each `-ro`), only
steps 2 and 3 change: the run would sign in once, before stage 0, with a configuration for the
`plan` identity, and on reaching each stage call
`gcloud config set auth/impersonate_service_account <ro>`; `stage-plan`'s identity check would then
read the impersonated account instead of the active one. The stage order, the stop, the key handling, the results and the
workflow stay as specified. Affected: the requirement "The run becomes each stage's read-only
identity only on reaching it" and `stage-plan`'s identity requirement.

### 3. Subcommand and settings

- `stage plan-run`, no further arguments (`usage: stage plan-run`). A subcommand of `stage`
  because it is made of `stage plan`; `stage plan <stage>` stays for single stages and tests.
  Name proposed (Open Questions 4).
- The stage list is fixed in code: `0-bootstrap`, `1-resman`, `2-workloads`. Not read from
  `tofu/` (a missing directory is a failure when reached, not a silent skip) and not from any
  setting (request point 5).
- Settings checked before any call: `SEED_PROJECT`, `STATE_BUCKET` (forms as in `stage-plan`),
  `WIF_PROVIDER` (`^projects/[0-9]+/locations/global/workloadIdentityPools/[^/]+/providers/[^/]+$`,
  from repository variable `GCP_WIF_PROVIDER`), `ACTIONS_ID_TOKEN_REQUEST_URL`,
  `ACTIONS_ID_TOKEN_REQUEST_TOKEN` (the runner sets them with `id-token: write`),
  `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`.
- Per stage, checked on reaching it: `STATE_KEY_<N>_<NAME>`, same form as `stage-plan`'s
  `STATE_KEY` (proposed names; Open Questions 1). The run never reads `STATE_KEY` from its own
  environment: it sets it per stage.
- Environment of external calls: the run removes every `STATE_KEY_*` variable and any caller
  `STATE_KEY`, then for stage S adds `STATE_KEY=<S's key>` to what the single-stage code gets.
  `gcloud` calls therefore see only the current stage's key; `tofu` calls get the environment
  `stage-plan` builds (which already strips `ACTIONS_ID_TOKEN_REQUEST_*`, so the request token
  never reaches OpenTofu).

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
here (and to the spec). `-var` on the command line would win over `*.auto.tfvars` too, but would
change `stage-plan`'s exact calls; the stages are not to set tokens in tfvars (Risks).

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
      - run: go run ./cmd/stage plan-run   # env: settings from vars.GCP_* and vars.GCP_STATE_KEY_*
```

No `if:`, no inputs, no App or Gandi token, no secret. `gcloud` comes with the runner image.
Behaviour tests read the file as text (`tests/behaviour/workflows/`, standard library only, no
YAML parser); actionlint checks it in ci.

### 8. Test support additions

The fakes are stateless and match on argv only, but a run makes the same `gcloud auth list` and
`tofu plan` call once per stage with different answers. `fakecli` gains, as test code with its
own unit tests:
- `Rule.Dir`: match only when the call's working directory ends with this path
  (`tofu/1-resman`);
- `Rule.Times`: match only the first N calls the rule matched (counted from the call log), so
  `auth list` can answer `bootstrap-ro`, then `resman-ro`, then `workloads-ro`;
- `Call.Files`: for each argument, the whole argument or the text after its first `=`, that names
  an existing regular file at the time of the call, its content; so a test can read the
  credential configuration given to `gcloud auth login`.

## Risks / Trade-offs

- [`gcloud auth login --cred-file` behaviour with an external-account file is assumed from
  gcloud's docs, not tried] → the owner checks it once against a real runner before relying on
  it; it sits in one call and one scenario. Fallback: `CLOUDSDK_AUTH_CREDENTIAL_FILE_OVERRIDE`
  per call.
- [The credential file holds the runner's OIDC request token for a moment] → private temp
  directory, mode 0600, outside the workspace (never uploaded), removed per stage and at exit;
  the same file `google-github-actions/auth` writes. The token is short-lived and job-scoped.
- [Earlier stages' identities stay credentialed in `gcloud`'s config until the job ends] →
  OpenTofu only ever gets the current stage's access token; earlier identities are not later
  ones, so points 1 and 4 hold. A `gcloud auth revoke` per stage was left out to keep calls few.
- [A stage's `*.auto.tfvars` could set a token variable and win over `TF_VAR_`] → stage code is
  reviewed; no stage may carry tokens in files (they're ephemeral variables). Not checked here.
- [GitHub summary per step is capped at 1 MiB; three plans are written by one step] → accepted;
  a stop at the first change usually keeps it to one or two plans.
- [Fixed stage list] → adding a stage is a spec and code change, which is wanted: stage order is
  behaviour.

## Migration Plan

Nothing live changes until the owner sets `GCP_STATE_KEY_0_BOOTSTRAP`, `GCP_STATE_KEY_1_RESMAN`,
`GCP_STATE_KEY_2_WORKLOADS` and the identity provider grants each `-ro` account to the `plan`
environment. Until then a run of `plan.yaml` stops at the first missing setting or sign-in.
`plan.yaml` on this branch runs only by hand; `push` to `main` takes effect at the cut-over.
Rollback: delete `plan.yaml`; `stage plan <stage>` is unaffected apart from the token
placeholders.

## Open Questions

For the owner. The design holds either way; each answer changes one setting name or one call.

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
3. **Direct sign-in as `-ro` or impersonation** (change 1's Open Question 4, still undecided).
   Designed for direct sign-in; Decision 2 says what changes for impersonation. Either way the
   switch happens inside the command, per stage, on reaching it.
4. **New names in this change:** subcommand `plan-run`, setting `WIF_PROVIDER` (for
   `GCP_WIF_PROVIDER`, following `SEED_PROJECT`/`STATE_BUCKET`), the summary wording ("Stage to
   apply", "Not planned", "Nothing to apply"), and `tests/behaviour/workflows/`.
5. **Trigger branch.** "On a merge to main" is `push: branches: [main]`; on this branch the
   workflow runs only by hand until the cut-over. Should it also run on pushes to `spec-first`
   before then?
