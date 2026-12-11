# Design

## Context

The branch has no Go code yet, no `tofu/` stages and no test support; only ci, the toolchain
action and the OpenSpec setup exist. This change is the first command, so it also lays down the
package layout and the test support every later command will use. Motivation: proposal.md, Why.
Kept names and objects: the shared constraints from main (service accounts
`tackler-<name>-ro/-rw@<seed project>`, the bucket in `GCP_STATE_BUCKET`, state prefixes equal to
the stage directory, key label `tackler-role=state-<stage directory>`, settings `STATE_BUCKET`,
`SEED_PROJECT`, `KEYRING`, "stage" instead of "root", `cmd/stage`).

## Goals / Non-Goals

**Goals:**
- `stage plan <stage>`, testable end to end with a fake `gcloud` and `tofu` on PATH.
- Exact, minimal external calls, fixed in the spec so behaviour tests can assert them.
- Test support (`fakecli`, `clitest`) general enough for the next commands.

**Non-Goals:**
- The Plan workflow (`plan.yaml`): signing in through the identity provider as `-ro`, App and
  Gandi tokens for non-Google providers, plan IDs, `plan-meta.json`, sealing, uploading the plan.
  They come in later changes and call this command.
- Adopting existing objects into an empty state (the "approved run that reads the live objects").
- Stage contents (`tofu/<n>-<name>/`): tests use an empty directory and a fake `tofu`.
- Re-checking the state generation after the plan (Apply will compare it; see Risks).

## Decisions

### Layout

```
cmd/stage/main.go                  thin: os.Args, env, exit code -> internal/stage
internal/stage/                    argument and settings checks, the plan steps, results
internal/run/                      runs an external command: argv, dir, env, stdout/stderr capture
                                   and pass-through, exit code
internal/testsupport/fakecli/      fake gcloud and tofu: record calls, answer as scripted
internal/testsupport/clitest/      build a cmd/<command> once, run it in a temp dir with fakes
tests/behaviour/stage/plan_test.go behaviour tests, one per spec scenario, built binary only
```

Standard library only. `internal/stage` exposes one entry point (for example
`Main(args []string, env []string, stdout, stderr io.Writer) int`) so unit tests can drive it
with a fake runner; behaviour tests only use the binary. Exact Go names are the implementer's.

### Command interface

- `stage plan <stage>`; no flags at all. Arguments other than exactly these two exit 2 with
  `usage: stage plan <stage>`. No flag means no way to add a refresh mode or pass OpenTofu args.
- Run from the repository root; the stage directory is `tofu/<stage>/`. `<stage>` must match
  `^[0-9]+-[a-z][a-z0-9-]*$` and the directory must exist, else `unknown stage <stage>`.
- The identity name is the part after `<n>-`: `0-bootstrap` -> `bootstrap`, `1-resman` ->
  `resman`, `2-workloads` -> `workloads`; the account is
  `tackler-<name>-ro@<SEED_PROJECT>.iam.gserviceaccount.com`.
- Exit codes: 0 plan made (changes or none), 1 stopped, 2 usage.
- Messages: one `::error::<message>` line on stderr (the runner turns it into an annotation).
  Settings problems are collected and reported together.

### Settings (environment variables)

| Setting | Form checked | Source in the later workflow |
|---|---|---|
| `SEED_PROJECT` | `^[a-z][a-z0-9-]{4,28}[a-z0-9]$` | repository variable `GCP_SEED_PROJECT` |
| `STATE_BUCKET` | `^[a-z0-9][a-z0-9_.-]{1,61}[a-z0-9]$` (no `gs://`) | `GCP_STATE_BUCKET` |
| `STATE_KEY` | `^projects/[^/]+/locations/[^/]+/keyRings/[^/]+/cryptoKeys/[^/]+$` | proposed, see Open Questions |
| `GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY` | set and non-empty | the Actions runner |

`KEYRING` is not a Plan setting: Plan never needs the ring, only its stage's key. Main's
`REFRESH` and `IDENTITY` are not read.

### Steps and external calls

Order, for stage `S` = `<n>-<name>`, bucket `B`:

1. Check arguments. Remove a stale `tofu/S/plan.tfplan` as soon as the stage directory is known
   (before the settings check, so no stop leaves one behind). Check settings and stage (no
   external call).
2. `gcloud auth list --filter=status:ACTIVE --format=value(account)` - must print exactly the
   `-ro` account (trimmed). The job is signed in as that account by the later workflow (the
   identity provider grants it directly); Plan does not impersonate, so the job holds no
   broader Google credential to impersonate from.
3. `gcloud storage objects describe gs://B/S/default.tfstate --format=value(generation)` - the
   only read before OpenTofu; it gives the state version and tells a missing state from an
   unreadable one. Missing = exit non-zero and stderr contains `matched no objects`; anything
   else non-zero or a non-integer output = can't read. This runs before `tofu init` because the
   gcs backend writes an empty state when it finds none, which Plan must never do.
4. `gcloud auth print-access-token` - the token OpenTofu uses. Printed to stdout as
   `::add-mask::<token>` immediately, before anything else is printed.
5. In `tofu/S/`: `tofu init -input=false -no-color -lock=false -backend-config=bucket=B
   -backend-config=prefix=S`.
6. In `tofu/S/`: `tofu plan -input=false -no-color -lock=false -refresh=false -detailed-exitcode
   -out=plan.tfplan`. Exit 0 = no changes (delete `plan.tfplan`), 2 = changes, else stop.
7. Only on changes, in `tofu/S/`: `tofu show -json plan.tfplan` - modules touched.

`tofu`'s stdout and stderr are passed through to the command's; `tofu plan`'s stdout is also
kept for the summary. `gcloud`'s stdout is captured, never echoed.

### Environment for `tofu`

Start from the command's environment, then remove every variable whose name starts with
`GOOGLE_`, `CLOUDSDK_`, `ACTIONS_ID_TOKEN_REQUEST_` or `TF_CLI_ARGS`, and `TF_ENCRYPTION`; then
set `GOOGLE_OAUTH_ACCESS_TOKEN=<token>`, `TF_ENCRYPTION=<below>`, `TF_IN_AUTOMATION=1`,
`TF_INPUT=0`. Both the gcs backend and the google provider read `GOOGLE_OAUTH_ACCESS_TOKEN`, so
the token never goes on a command line. Removing `ACTIONS_ID_TOKEN_REQUEST_*` keeps OpenTofu
from minting another credential through the runner's OIDC endpoint. Removing `TF_CLI_ARGS*`
keeps anyone from adding `-refresh=true` or `-lock=true` from outside.

### Encryption

`TF_ENCRYPTION` is exactly (with `<STATE_KEY>` replaced):

```hcl
key_provider "gcp_kms" "stage" {
  kms_encryption_key = "<STATE_KEY>"
  key_length         = 32
}
method "aes_gcm" "stage" {
  keys = key_provider.gcp_kms.stage
}
state {
  method   = method.aes_gcm.stage
  enforced = true
}
plan {
  method   = method.aes_gcm.stage
  enforced = true
}
```

`enforced = true` makes OpenTofu refuse to read or write unencrypted state or plan; with no
`fallback`, plaintext state is never accepted either. A missing `STATE_KEY` stops the command
before any call (settings check), so OpenTofu never runs without this block.

### Results

- `GITHUB_OUTPUT` (appended): `changes=true|false`, `modules=<sorted, comma-separated, unique>`,
  `state-generation=<generation from step 3>`. `modules` takes each `resource_changes[]` entry
  whose `change.actions` is neither `["no-op"]` nor `["read"]`, and the first segment of its
  `module_address` (`module.repos.module.x["a"]` -> `repos`, `module.labels["k"]` -> `labels`);
  entries with an empty `module_address` add no name. Output-only changes make `changes=true`
  with `modules=` empty.
- `GITHUB_STEP_SUMMARY` (appended):

  `````text
  ## Stage 1-resman

  Changes: yes (modules: labels, repos)
  State generation: 1700000000000001

  ````text
  <tofu plan stdout, verbatim>
  ````
  `````
  `Changes: yes` without the parenthesis when `modules` is empty; `Changes: none` for no
  changes. A four-backtick fence so triple backticks in plan text don't close it.
- Results are written only after every step succeeded; a stop writes neither file.
- The saved plan is `tofu/<stage>/plan.tfplan` (encrypted by OpenTofu). It is removed on no
  changes and on every stop after the stage is known.

### Test support

- `fakecli`: one small Go program (in `internal/testsupport/fakecli/`) installed by the helper
  under the names `gcloud` and `tofu` in a temp bin directory. A test scripts answers per call
  through a JSON file the helper writes: match on argv (exact or prefix), answer with stdout,
  stderr, exit code and files to create relative to the call's directory (for `-out=plan.tfplan`).
  Each call is appended to a JSONL log: program, argv, working directory, full environment. An
  unscripted call fails loudly (exit 99) so unexpected calls show up as failures. The Go API
  gives the recorded calls back to the test.
- `clitest`: builds `./cmd/<command>` once per test binary (`go build` with the test's own
  environment), then runs it in a fresh temp working directory (with `tofu/<stage>/` made by the
  test), with `PATH` holding only the fake bin directory, an environment the test gives
  (nothing inherited), and `GITHUB_OUTPUT`/`GITHUB_STEP_SUMMARY` as temp files. Returns exit
  code, stdout, stderr, the two files' contents and the recorded calls.
- Each helper has its own unit tests (`package fakecli_test`, `package clitest_test`).

## Risks / Trade-offs

- [The "no state" test depends on gcloud's wording `matched no objects`] -> confirmed by the
  owner against a real gcloud before Apply depends on it; the text sits in one constant and one
  scenario.
- [Data sources are read during plan even with `-refresh=false`] -> stage code must not read
  managed objects through data sources; the `-ro` identity's missing viewer roles (change 5)
  make such a read fail instead of silently succeeding. Not checked by this command.
- [The state may change between step 3 and the plan] -> the reported generation is then older
  than the state planned against, so Apply's comparison refuses; safe direction. A re-check after
  the plan was left out to keep the calls minimal.
- [A wrong but well-formed `STATE_KEY` (another stage's key)] -> decryption fails and the plan
  stops as "tofu init/plan failed"; Plan can't check the key's label without a lookup.
- [If writing `GITHUB_STEP_SUMMARY` fails after `GITHUB_OUTPUT` was written, the outputs stay]
  -> the run still exits 1 and removes the saved plan, so nothing downstream can use it.
- [Plan's stdout in the summary could be large] -> GitHub caps a summary at 1 MiB per step;
  accepted for now.
- [Stages using the GitHub or Gandi providers need tokens this command doesn't supply] -> the
  workflow change adds them; this command passes no non-Google variables away except those
  listed.

## Migration Plan

Nothing live changes: no workflow calls the command yet. The workflow change later sets the
settings and signs the job in as the stage's `-ro` account.

## Open Questions

Both are proposed, awaiting the owner. Each is kept to a single setting or scenario so it is
easy to change.

1. **How the state key reaches Plan, and its name** (proposed, awaiting the owner). Proposal:
   setting `STATE_KEY`, the key's full resource name
   (`projects/<seed>/locations/europe-north1/keyRings/<ring>/cryptoKeys/<key>`), so Plan needs
   neither `KEYRING` nor a lookup. The later workflow would fill it from one repository variable
   per stage, `GCP_STATE_KEY_<STAGE>` with the stage directory upper-cased and `-` as `_`
   (`GCP_STATE_KEY_1_RESMAN`), set by hand like the other `GCP_*` variables (or by the
   bootstrap program, which may look keys up). Alternatives: only the key's short name plus
   `KEYRING` (two settings, still no lookup); a committed `config/gcp/state-keys.yaml` (puts a
   kept ID in the repository, against "no kept ID in code"). Changing the name touches the
   settings table and the scenarios that name `STATE_KEY`.
2. **Whether a stage with no state stops Plan** (proposed, awaiting the owner). Proposal: yes,
   as the request reads "minimum read, creates nothing": the command checks for the state object
   before `tofu init` (whose gcs backend would otherwise write an empty state) and stops with
   "stage S has no state yet; it needs an approved run that reads the live objects". The
   alternative, planning against an empty state, would need OpenTofu run without a backend
   write, and its plan would propose creating kept objects (see the kept-objects rule); main
   let `-ro` create the first state. Changing it affects the requirement "A stage with no state
   is not planned" and step 3 only.
3. **Saved plan file name.** `plan.tfplan` is new naming here. The shared constraints mention
   `fresh.tfplan` (issue 35), whose meaning is not in this change's inputs, so it is not used;
   rename if issue 35 meant this file.
4. **Signing in as `-ro` directly instead of impersonating it** (a departure from main, flagged
   for the owner). Main's job signed in as a `plan` identity and impersonated each stage's
   `-ro`. Here the job signs in as the stage's `-ro` itself, so no broader Google credential is
   in the job. Cost: the Plan workflow signs in once per stage, and the identity provider grants
   `-ro` to the `plan` environment directly (an IAM binding, free to change). Switching back to
   impersonation touches the identity requirement and steps 2 and 4.
