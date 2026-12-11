# Proposal

## Why

On main one Plan run plans all three stages, so a later stage is planned against an earlier one
as it was before that stage's own pending changes, and the operator picks stages by hand while
bootstrapping. Issue 29 decided that a run stops at the first stage with changes. Main also
decides which stage runs in workflow conditions that no test reaches, and mints GitHub and Gandi
read credentials for Plan, which the owner has since ruled out. `stage plan` (change 1) plans one
stage; this change makes the Plan run out of it.

## What Changes

- New subcommand `stage plan-run` (in `cmd/stage`, logic in `internal/stage`; name proposed). It
  plans `0-bootstrap`, `1-resman`, `2-workloads` in that order, each exactly as `stage plan`
  does, and stops at the first stage with changes. It takes no arguments and reads no setting
  that changes which stages are planned or how.
- The command itself acts as each stage's read-only account when it reaches that stage, by
  impersonation as on main: the job signs in once (`google-github-actions/auth` with the `plan`
  environment's workload identity, no service account), and every Google call the command makes
  for stage `<n>-<name>` impersonates `tackler-<name>-ro@<seed>.iam.gserviceaccount.com`
  (`gcloud ... --impersonate-service-account=<account>` for the access token and the state read;
  OpenTofu gets only the access token minted that way). A later stage's account, state key
  setting, state and directory are never used before the run reaches it. This puts the "which
  stage next, where to stop" decision in the binary, where behaviour tests reach it through the
  fakes' recorded calls, and out of workflow `if:` conditions. The command writes no credential
  file and changes no `gcloud` sign-in. Impersonation is the recommended choice, pending the
  owner's confirmation (design.md, Decision 2).
- `stage plan` impersonates its stage's `-ro` account the same way, in place of change 1's check
  that `gcloud` is already signed in as it.
- Each stage's state key comes from its own setting (`STATE_KEY_0_BOOTSTRAP`,
  `STATE_KEY_1_RESMAN`, `STATE_KEY_2_WORKLOADS`; names proposed), checked only when the stage is
  reached, so a run during bootstrap succeeds without the later stages' keys.
- Results: at most one stage to apply (`stage`, `changes`, `modules`, `state-generation` in
  `GITHUB_OUTPUT`); on the run page each planned stage's plan, the stages not planned and that
  the next run plans them after the stopping stage is applied, the modules that need write access
  when the stage to apply is `2-workloads`, or "nothing to apply". A stage that can't be planned
  fails the run with no stage reported.
- Every `tofu` call (of `stage plan` and of `stage plan-run`) gets the placeholder `none` for every
  module token and the Gandi token, and no GitHub or Gandi credential from the environment, so
  `2-workloads` is planned from its state alone.
- New workflow `.github/workflows/plan.yaml` ("Setup · Plan", environment `plan`, concurrency
  `tackler-state`): started by hand or on a push to main, no inputs, no `if:`, no App or Gandi
  token; it signs in once to Google Cloud and runs `stage plan-run`.
- Test support grows what the scenarios need: fake rules that match a call's working directory
  (the same `tofu plan` call answers differently per stage).
- Not carried over from main: the inputs "Roots to plan" and "Changes made outside Tackler", the
  refresh mapping, planning stages after one with changes, read-only App tokens and `gandi-read`
  in Plan and their revocation.

## Capabilities

### New Capabilities
- `plan-run`: the Plan run over all stages in order, stopping at the first with changes, acting
  as each stage's read-only account in turn. Requirements added:
  - Run the Plan with `stage plan-run`
  - The run's settings are checked before anything is called
  - Stages are planned in order and the run stops at the first with changes
  - The run acts as each stage's read-only account only on reaching it
  - A later stage needs nothing before it is reached
  - A stage that can't be planned fails the run
  - The run reports at most one stage to apply
  - The run page says what was planned and what comes next
  - No setting changes which stages are planned or how
  - The Plan workflow only runs the command

### Modified Capabilities
- `stage-plan`:
  - Modified: "Plan one stage with `stage plan <stage>`" (the scenario "Wrong arguments" no
    longer treats `plan-run` as a wrong first argument).
  - Modified: "Plan reads only its own stage's state, with the key it is given" (new exact calls:
    the impersonated access token first, then the impersonated state read, then `tofu`).
  - Modified: "Plan creates and changes nothing" (the `gcloud` calls allowed, each impersonating
    the stage's `-ro`).
  - Modified: "A stage with no state is not planned" and "A plan that can't be trusted stops with
    its cause and no result" (the access token now comes before the state read, so these stops
    only say no `tofu` is called).
  - Added: "OpenTofu gets no GitHub or Gandi credential" (placeholders `none` for the module and
    Gandi tokens, winning over the environment).
  - Added: "The plan acts as the stage's read-only account by impersonation" (every `gcloud` call
    names the stage's `-ro` account with `--impersonate-service-account`, OpenTofu gets the token
    minted that way, a failed impersonation stops).
  - Removed: "The plan runs as the stage's read-only identity" (the check of `gcloud`'s active
    account; replaced by the requirement above, since its scenarios about the active account no
    longer hold).

## Impact

- Code: `internal/stage` (impersonation in the plan of one stage; that plan becomes callable from
  the run with its results collected; the run; the placeholder variables), `cmd/stage` unchanged
  apart from the dispatch `internal/stage` does. Standard library only.
- Test support: `internal/testsupport/fakecli` (rule option `Dir`), `clitest` unchanged. New behaviour tests in `tests/behaviour/stage/` (plan-run) and
  `tests/behaviour/workflows/` (plan.yaml read as text).
- New workflow `plan.yaml`, signing in with repository variable `GCP_WIF_PROVIDER` (kept from
  main); new settings `STATE_KEY_<STAGE>` (from repository variables `GCP_STATE_KEY_<STAGE>`,
  proposed). Google Cloud needs no new structure: the `plan` environment's principal set already
  holds `roles/iam.serviceAccountTokenCreator` on each `-ro` account (main's
  `tofu/0-bootstrap/access.tf`). Nothing live changes until the owner sets the variables.
- Docs: `docs/design.md` (Plan run section; the Plan section's identity and external calls),
  CLAUDE.md, README.md.
