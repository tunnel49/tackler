# stage-untaint Specification

## Purpose

Clear OpenTofu's taint on one object of one stage, when the object is correct and only a failed
read-back left it tainted: in the approver's own run, as the stage's read-write account, and
nothing else.

Conventions used in the scenarios below. "A valid untaint" is
`stage untaint 1-resman google_folder.units`, started in a directory that holds `tofu/1-resman/`
with a `main.tf`, with the settings `SEED_PROJECT=example-seed`, `STATE_BUCKET=example-state` and
`KEYRING=projects/example-seed/locations/europe-north1/keyRings/example-ring`. In a valid untaint
the stage's read-write access (that of `tackler-resman-rw@example-seed.iam.gserviceaccount.com`)
can be obtained and gives the token `ya29.token-rw`, the state object
`gs://example-state/1-resman/default.tfstate` exists, the key ring, listed with the job's own
sign-in, holds the keys `stage-apply`'s conventions name (stage `1-resman`'s is `key-1`),
OpenTofu succeeds, and the stage's state holds `google_folder.units`, tainted, and
`google_folder.other`, not tainted. The object "was untainted" when OpenTofu was asked, in
`tofu/1-resman/`, to clear the taint of exactly that address. "Stops" means: exit code 1, one
line on stderr that starts with `::error::` and names the cause, and nothing untainted. How the
access is obtained and the exact calls are in design.md; the scenarios state only what results.

## Requirements

### Requirement: Untaint one object of one stage with `stage untaint <stage> <address>`
The command `stage untaint <stage> <address>` SHALL clear OpenTofu's taint on the object at
`<address>` in the state of the stage directory `tofu/<stage>/`, and exit 0 when it did. It SHALL
take exactly the three arguments `untaint`, a stage and an address, and no flags. It SHALL make no
plan, apply nothing, and obtain no GitHub credential.

#### Scenario: A tainted object is untainted
- **WHEN** a valid untaint is made
- **THEN** the command exits 0 and `google_folder.units` was untainted, exactly once
- **AND** no `tofu` call plans or applies, and stdout holds a line that names `google_folder.units`, stage `1-resman` and `Setup · Plan`

#### Scenario: Wrong arguments to untaint
- **WHEN** the command is run as `stage untaint`, `stage untaint 1-resman`, `stage untaint 1-resman google_folder.units google_folder.other`, `stage untaint -lock=false google_folder.units` or `stage untaint 1-resman -allow-missing`
- **THEN** it exits 2 and prints a usage line `usage: stage untaint <stage> <address>` on stderr
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: A malformed address is refused
- **WHEN** a valid untaint is made but the address is `google_folder.units google_folder.other`, `google_folder`, `data.google_folder.units` or `module.unit`
- **THEN** it stops with a message that contains `not a resource address` and the address
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Unknown stage to untaint
- **WHEN** the command is run as `stage untaint 3-nothing google_folder.units` where `tofu/3-nothing/` does not exist, or as `stage untaint resman google_folder.units`, with valid settings
- **THEN** it stops with a message `unknown stage <stage>` that names the stage
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Stage 2's object is untainted without GitHub settings or an image
- **WHEN** a valid untaint is made but for stage `2-workloads` and the address `google_cloud_run_v2_service.tackler` (tainted in its state; tackler#132's production case), with `tofu/2-workloads/` declaring `signin_image` and `owner`, and none of `GITHUB_API_URL`, `GITHUB_REPOSITORY_OWNER`, `SIGNIN_IMAGE` and `SIGNIN_IMAGE_LAYOUT` set
- **THEN** the command exits 0 and `google_cloud_run_v2_service.tackler` was untainted in `tofu/2-workloads/`, with the read-write access of `tackler-workloads-rw@example-seed.iam.gserviceaccount.com`
- **AND** OpenTofu gets `none` as the token of each of the modules `repos`, `labels` and `planning`

### Requirement: Untaint's settings are checked before anything is called
Before calling any external command the command SHALL check `SEED_PROJECT`, `STATE_BUCKET` and
`KEYRING`, the stage and the address, and SHALL stop naming every problem with the settings it
finds.

#### Scenario: Untaint settings are missing or malformed
- **WHEN** a valid untaint is made with `KEYRING` and `SEED_PROJECT` unset, and again with `STATE_BUCKET=gs://example-state`
- **THEN** it stops with one message that names both settings (the first time) or `STATE_BUCKET` (the second)
- **AND** it calls neither `gcloud` nor `tofu`

### Requirement: Untaint uses only the stage's read-write access and key
The command SHALL use the stage's state with only the read-write access of
`tackler-<name>-rw@<SEED_PROJECT>.iam.gserviceaccount.com` (masked, never shown) and no GitHub
credential, and SHALL find the stage's key by its label and encrypt as `stage apply` does.

#### Scenario: The object is untainted with the stage's read-write access
- **WHEN** a valid untaint is made with `GOOGLE_OAUTH_ACCESS_TOKEN=ya29.ambient`, `GITHUB_TOKEN=ghs_ambient`, `TF_VAR_token_repos=ghs_example` and `TF_ENCRYPTION` set to a configuration with an `unencrypted` method in its environment
- **THEN** every `tofu` call gets only the read-write access of `tackler-resman-rw@example-seed.iam.gserviceaccount.com` and the encryption configuration with `kms_encryption_key = "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/key-1"`; no read-only account's and no other stage's access is obtained
- **AND** none of `ya29.ambient`, `ghs_ambient`, `ghs_example` and `unencrypted` reaches OpenTofu
- **AND** stdout holds `::add-mask::ya29.token-rw` before OpenTofu is first run, and `ya29.token-rw` appears nowhere else in stdout or stderr and in no argument of any call

#### Scenario: Only an approved run can act as the stage
- **WHEN** a valid untaint is made but the read-write access of `tackler-resman-rw@example-seed.iam.gserviceaccount.com` is refused, printing `PERMISSION_DENIED` on standard error
- **THEN** it stops with a message that contains `can't act as tackler-resman-rw@example-seed.iam.gserviceaccount.com`, `Setup · Untaint` and `PERMISSION_DENIED`
- **AND** it calls no `tofu`

#### Scenario: Untaint's key is missing or the ring can't be listed
- **WHEN** a valid untaint is made but the key ring holds no key labelled `tackler-role=state-1-resman`, and again but listing the keys of the key ring fails
- **THEN** it stops with a message that contains `tackler-role=state-1-resman` (the first time) or `can't list the keys of projects/example-seed/locations/europe-north1/keyRings/example-ring` (the second)
- **AND** the read-write access is not obtained and it calls no `tofu`

### Requirement: Only a tainted object in the state is untainted
Before clearing a taint the command SHALL check that the stage has a state, that the address is
an object in it and that the object is tainted, and SHALL stop before any write otherwise. It
SHALL never show the state.

#### Scenario: The stage has no state
- **WHEN** a valid untaint is made but the state object `gs://example-state/1-resman/default.tfstate` does not exist
- **THEN** it stops with a message that contains `stage 1-resman has no state`
- **AND** it calls no `tofu`

#### Scenario: An address not in the state is refused
- **WHEN** a valid untaint is made but the address is `google_folder.missing`
- **THEN** it stops with a message that contains `google_folder.missing` and `is not in the state of stage 1-resman`
- **AND** nothing was untainted

#### Scenario: An object that isn't tainted is refused
- **WHEN** a valid untaint is made but the address is `google_folder.other`
- **THEN** it stops with a message that contains `google_folder.other` and `is not tainted`
- **AND** nothing was untainted

#### Scenario: The state is never shown
- **WHEN** a valid untaint is made in which the state holds the value `example-state-secret`
- **THEN** `example-state-secret` appears nowhere in stdout or stderr

### Requirement: OpenTofu's own error reaches the log
When an OpenTofu step fails, the command SHALL stop with a message that names the step and the
stage and holds OpenTofu's standard error (spec `upstream-errors`).

#### Scenario: OpenTofu's error reaches the log
- **WHEN** a valid untaint is made but OpenTofu's initialisation fails, and again but reading the state fails, and again but clearing the taint fails, each printing `Error: example failure` on standard error
- **THEN** it stops with a message that contains `stage 1-resman` and `Error: example failure`, and the third time `tofu untaint failed for stage 1-resman`

### Requirement: The Untaint workflow only runs the commands
`.github/workflows/untaint.yaml`, named `Setup · Untaint`, SHALL start only by hand with a stage
and an address, with no `if:`, no secret and no step that obtains a GitHub or Gandi credential.
In environment `apply` and concurrency group `tackler-state` it SHALL check the operator, build
Tackler's provider, and only then sign in to Google once and run `stage untaint` once. The
inputs SHALL never reach a shell line.

#### Scenario: Untaint starts by hand with a stage and an address
- **WHEN** `.github/workflows/untaint.yaml` is read as text
- **THEN** its `on:` holds `workflow_dispatch` and nothing else, with exactly the inputs `stage`, a required choice of `0-bootstrap`, `1-resman` and `2-workloads`, and `address`, a required string
- **AND** no line's key is `if:`, and its `name:` is `"Setup · Untaint"`

#### Scenario: Untaint's workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/untaint.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), and the only actions its steps use are `actions/checkout`, `./.github/actions/install-toolchain` and `google-github-actions/auth`
- **AND** the workflow's only permission is `contents: read`, and the job's only permissions are `contents: read` and `id-token: write`

#### Scenario: Untaint's steps run in order
- **WHEN** `.github/workflows/untaint.yaml` is read as text
- **THEN** after the checkout and the toolchain, its steps are, in this order and each exactly once: one whose `run:` builds Tackler's provider as the Plan workflow's step does; one whose `run:` contains `require-operator`; one that uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`; and one whose `run:` contains `stage untaint`
- **AND** no step builds the sign-in image, and no `run:` contains `tofu `

#### Scenario: The inputs never reach a shell line
- **WHEN** `.github/workflows/untaint.yaml` is read as text
- **THEN** no step's `run:` contains `${{`, and the step that runs `stage untaint` gets the stage and the address through `env:` from `inputs.stage` and `inputs.address`

#### Scenario: Untaint never runs beside Plan or Apply
- **WHEN** `.github/workflows/untaint.yaml` is read as text
- **THEN** it has concurrency group `tackler-state` with `cancel-in-progress: false`, and its job has `environment: apply` and a `timeout-minutes:`

#### Scenario: Untaint gets the seed project, bucket and key ring from repository variables
- **WHEN** `.github/workflows/untaint.yaml` is read as text
- **THEN** the step that runs `stage untaint` sets from repository variables exactly `SEED_PROJECT` from `vars.GCP_SEED_PROJECT`, `STATE_BUCKET` from `vars.GCP_STATE_BUCKET` and `KEYRING` from `vars.GCP_KMS_KEYRING`
- **AND** it gets nothing from `github.token`
