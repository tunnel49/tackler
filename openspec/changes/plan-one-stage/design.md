# Design

## Context

First code on `spec-first`: there is no Go package, test support or workflow yet. See
proposal.md for why. Constraints that hold for every change are in the analyst's
`00-kept-from-main` (service account names, the key label, the settings names).

## Goals / Non-Goals

**Goals:**
- The command `stage plan <stage>` as the specs describe, and nothing more.
- Test support that later changes reuse: a fake `gcloud` and `tofu` on PATH that records every
  call, and helpers to build and run a command the way a workflow does.

**Non-Goals:**
- The Plan workflow, stopping at the first stage with changes (change 2), sealing (change 3),
  Apply (change 4).
- Stage code under `tofu/`. The command plans whatever is in `tofu/<stage>/`.
- Stage 0's own state key variable (main's `TF_VAR_bootstrap_state_key`): no scenario asks for it;
  it comes with the change that writes stage 0's code.

## Decisions

### Command and package
`cmd/stage` (thin: arguments, environment, annotations, exit code) and `internal/stage` (the
logic), standard library only. The command takes a mode so `stage apply` can join it in change 4;
for now any mode but `plan` is a usage error (exit 2). Usage text: `usage: stage plan <stage>`.
The repository is `GITHUB_WORKSPACE`, or the working directory when that is empty.

### Exact calls (the interface the behaviour tests check)
In this order, stopping at the first failure:
1. Arguments and settings are checked; nothing is called on failure.
2. Key lookup, as the job's own identity (no token passed):
   `gcloud kms keys list --project=<p> --location=<l> --keyring=<r> --filter=labels.tackler-role=state-<stage> --format=value(name)`.
   One name per line of output. Not exactly one name → exit 1, "found N".
3. Token: `gcloud auth print-access-token --impersonate-service-account=tackler-<name>-ro@<seed>.iam.gserviceaccount.com`.
   Non-zero exit or empty output → exit 1, annotation names the account.
4. Mask: `::add-mask::<token>` on stdout when `GITHUB_ACTIONS` is set.
5. Generation: `gcloud storage objects describe gs://<bucket>/<stage>/default.tfstate --format=value(generation)`
   with `CLOUDSDK_AUTH_ACCESS_TOKEN=<token>`. Exit 0 with a number → that number. Non-zero exit
   with "not found" or "404" in stderr (any case) → `none`. Anything else → exit 1, title
   "<stage>: can't read the state". Read before init, so a failure plans nothing.
6. `tofu init -input=false -backend-config=bucket=<bucket>` in `tofu/<stage>`.
7. `tofu plan -input=false -lock=false -refresh=false -detailed-exitcode -out=plan.tfplan`.
8. On exit 2 only: `tofu show -json plan.tfplan`, then `tofu show -no-color plan.tfplan`.
   On exit 0: remove `plan.tfplan`.

Every `tofu` call runs in `<repo>/tofu/<stage>` with `GOOGLE_OAUTH_ACCESS_TOKEN=<token>` and
`TF_ENCRYPTION` set; init and plan stream their output to the log.

Why the key lookup runs as the job's identity: it reads a label in the ring, which design.md
chose ("found by label") and `00-kept-from-main` requires (keys are never named in code). The
`-ro` identity is used for everything that touches the stage's state.

### Encryption configuration
`TF_ENCRYPTION` is HCL: `key_provider "gcp_kms" "main"` with `kms_encryption_key = "<key>"` and
`key_length = 32`, `method "aes_gcm" "main"` using it, and `state` and `plan` blocks both using
that method. The tests check that the key appears as `kms_encryption_key` and that `state` and
`plan` blocks are present.

### Outputs and run page
`GITHUB_OUTPUT` gets `changes=<true|false>`, `generation=<n|none>`, `modules=<JSON array>`,
one per line, only after the plan succeeded. `GITHUB_STEP_SUMMARY` gets `## Stage <stage>`, then
the plan text in a fenced block, or `No changes.`. Text over 300,000 characters is cut there and
followed by a line saying it was cut. Either file may be unset outside Actions: nothing is written.

`modules` comes from `resource_changes[].module_address` in `tofu show -json`: entries whose
actions are only `no-op` or `read` are skipped, as are addresses outside a module; the rest are
reduced to the first module name without its index, deduplicated and sorted.

### Errors
`::error title=<title>::<message>` on stdout and exit 1. Titles: `stage` for settings,
`<stage>` for key and identity errors, `<stage>: init failed`, `<stage>: plan failed`,
`<stage>: can't read the state`.

### Test support (from main's design, rewritten here)
- `internal/testsupport/fakecli`: one binary installed as `gcloud` and `tofu`. It answers from
  scripted rules (first rule whose command line starts with a prefix, optionally once) and
  appends each call (line, working directory, `GOOGLE_*`/`CLOUDSDK_*`/`TF_*` environment) to a
  log. A rule may also create a file in the working directory, so a test can stand in for
  `tofu plan` writing `plan.tfplan`.
- `internal/testsupport/clitest`: builds a command once per test binary, installs the fake for one
  test, runs the command with a given environment and directory, and returns exit code, output and
  the recorded calls.
- Behaviour tests in `tests/behaviour/stage/` use only these and the built binary. Each test's
  name or a comment above it names the scenario it covers.

## Risks / Trade-offs

- [The fake accepts any flags a real gcloud or tofu would refuse] → the exact calls are fixed
  above and checked by tests; a real-tofu test comes with the first stage code.
- [Error detection for "no state yet" relies on gcloud's message text] → both "not found" and
  "404" are accepted, the rest fails closed (exit 1) rather than reporting `none`.
