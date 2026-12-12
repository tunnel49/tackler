# Proposal

## Why

Stage `2-workloads` manages GitHub and DNS, each module through its own credential, and Apply
refuses it today: change 4 left `stage apply 2-workloads` stopping before any call because Apply
held no GitHub or Gandi access (change request 4, point 8, split off as request 4b). Apply now
plans again against the live objects (issue 35), which reads every module, so every module needs
read access for that plan and the changed ones need write access to apply. Main's rule stays:
least privilege per module, one GitHub App per module, App keys that never leave Cloud KMS.

## What Changes

- `stage apply 2-workloads` works: verified and applied as change 4 specifies, with each module
  given its own credential, obtained, scoped and revoked by the command itself (no workflow
  condition decides any of it).
  - **Read access for the new plan, every module:** a token from the read-only App
    `tunnel49-tackler-readonly`, narrowed to the read half of that module's App permissions, for
    `repos`, `labels` and `planning`; the Gandi read token (`gandi-read`) for `dns`.
  - **Write access only for the modules the sealed plan changes, and only after the plans
    agree:** a token from that module's own App (`tunnel49-tackler-<module>`), limited to that
    App's permissions; the Gandi write token (`gandi-write`) for `dns`, which is not even read
    when the plan does not change DNS. Every other module applies with its read credential.
  - Which modules get write access is taken from the approved plan itself (the sealed plan the
    approver read); nothing typed, set or inherited when Apply starts can widen it.
  - Each credential reaches only its own module's input; no other GitHub or Gandi credential
    reaches OpenTofu.
  - App private keys never reach the job: Cloud KMS signs each App's login, found by the key's
    `tackler-role` label. Every token is masked and never shown in the log, the run page, an
    argument or a file.
  - Every GitHub token the run made is revoked when the run ends, applied, failed or refused
    for a difference; a token that can't be revoked is a warning (it expires within the hour).
  - A credential that can't be obtained stops Apply before anything is written, naming the
    module and never a secret.
  - The run page says, before anything is written, which modules were given write access.
- Stages `0-bootstrap` and `1-resman` are unchanged: they need no module credential and keep
  the `none` placeholders. Plan keeps the placeholders for every stage.
- The Apply workflow still stores no credential and decides nothing; its Apply step now also
  gets the key ring (`KEYRING` from `vars.GCP_KMS_KEYRING`, main's name).
- Data: the App manifests `config/github/apps/<role>.json` (main's, unchanged) and the client
  IDs beside them (`<role>.client-id`, main's form) are what the command reads to know each
  App's permissions and login.
- Test support: the fake GitHub API learns GitHub Apps (installation, installation tokens and
  their permissions, revocation); the fake `gcloud` can write an answer to a file named by an
  argument (for KMS signatures).
- Not carried over from main: giving modules the plan does not change no credential at Apply;
  minting read tokens in Plan; minting in workflow steps behind `if:` conditions.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stage-apply`:
  - ADDED "Stage 2's settings are checked before anything is called", "Stage 2 is applied
    with a credential for each module", "Write access only for the
    modules the approved plan changes, after the plans agree", "A module's credential reaches
    only that module", "App keys stay in Cloud KMS", "Module credentials never show",
    "Every GitHub token the run made is revoked", "A credential that can't be obtained stops
    Apply before anything is written", "The run page names the modules given write access".
  - MODIFIED "Apply uses only the stage's read-write access" (Google access unchanged; GitHub
    and Gandi credentials only as the new requirements give them), "The Apply workflow only
    runs the commands" (on purpose: it still holds and stores no credential, checks the plan ID
    and the opened plan before any credential exists, and leaves every decision to the
    commands; credentials are now obtained by `stage apply`, and the Apply step gets `KEYRING`).
  - REMOVED "Stage 2 is not applied yet".

## Impact

- Code: `internal/stage` (stage 2's credentials, revocation, run page section; the stage 2
  refusal removed), a new package for GitHub App tokens (JWT, KMS signing through `gcloud`,
  installation tokens, revocation), `cmd/stage` unchanged in shape.
- Workflow: `.github/workflows/apply.yaml` gets `KEYRING` in the Apply step's `env:` and a
  reworded header; no new step, permission or condition.
- Config: `config/github/apps/{readonly,repos,labels,planning}.json` from main.
- Test support: `internal/testsupport/githubapi`, `internal/testsupport/fakecli`.
- Grants this relies on (stage 0's code, change 5, not on this branch): environment `apply`
  may sign with the `app-readonly` and `app-<module>` keys and read `gandi-read` and
  `gandi-write`, through the approved run's own sign-in.
- Docs: `docs/design.md`, `CLAUDE.md`, `README.md`, `docs/owner-review.md` (Change 4b).
