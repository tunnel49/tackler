# Spec Delta

## MODIFIED Requirements

### Requirement: The Apply workflow only runs the commands
`.github/workflows/apply.yaml` SHALL start only by hand with a plan ID, with no `if:`, no secret
and no step that obtains a GitHub or Gandi credential: only `stage apply` obtains them. In
environment `apply` and concurrency group `tackler-state` it SHALL check the operator, check the
plan ID, fetch and open the sealed plan, and only then sign in to Google once and run
`stage apply` once.

#### Scenario: Apply starts by hand with a plan ID
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** its `on:` holds `workflow_dispatch` and nothing else, with exactly one input, `plan`, which is required
- **AND** no line's key is `if:`, and its `name:` is `"Setup · Apply"`

#### Scenario: Apply's workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), and the only actions its steps use are `actions/checkout`, `./.github/actions/install-toolchain`, `actions/download-artifact` and `google-github-actions/auth`
- **AND** the workflow's only permission is `contents: read`, and the job's only permissions are `contents: read`, `actions: read` and `id-token: write`

#### Scenario: Apply's steps run in order
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** after the checkout and the toolchain, its steps other than the ones that build Tackler's GitHub provider and the sign-in image are, in this order and each exactly once: a step whose `run:` contains `require-operator`; one whose `run:` contains `plan-id check-run`; one that uses `actions/download-artifact`, pinned by commit hash, fetching artifact `plan` of the run `plan-id check-run` reported into a directory under the runner's temporary directory; one whose `run:` contains `plan-id open` with that directory; one that uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`; and one whose `run:` contains `stage apply`
- **AND** no `run:` contains `tofu `

#### Scenario: The plan ID never reaches a shell line
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** no step's `run:` contains `${{`, and the steps that run `plan-id check-run` and `plan-id open` get `PLAN_ID` from `inputs.plan` through `env:`

#### Scenario: Apply is told the stage by the opened plan
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the step that runs `stage apply` takes the stage and `PLANNED_GENERATION` through `env:` from the outputs `stage` and `state-generation` of the step that runs `plan-id open`
- **AND** it takes nothing from the output `modules`

#### Scenario: Plan and Apply never run at the same time
- **WHEN** `.github/workflows/apply.yaml` and `.github/workflows/plan.yaml` are read as text
- **THEN** both have concurrency group `tackler-state` with `cancel-in-progress: false`, and the Apply job has `environment: apply`

#### Scenario: Apply gets the same inputs as Plan
- **WHEN** `.github/workflows/apply.yaml` and `.github/workflows/plan.yaml` are read as text
- **THEN** the step that runs `stage apply` sets from repository variables (`vars.`) exactly the settings that the step that runs `stage plan-run` sets from them, each from the same variable, and `KEYRING` from `vars.GCP_KMS_KEYRING`
- **AND** it gets nothing from `github.token`

### Requirement: Stage 2's settings are checked before anything is called
For stage `2-workloads` the command SHALL also check, before any external call and in the same
message as the other settings, `GITHUB_API_URL`, `GITHUB_REPOSITORY_OWNER`, each App's
manifest (naming the App `t49-tackler-<name>`) and client ID in `config/github/apps/`, and
`SIGNIN_IMAGE_LAYOUT`, which SHALL name an OCI image layout holding the image `SIGNIN_IMAGE`
names. Other stages SHALL need none of them.

#### Scenario: Stage 2's settings are missing or malformed
- **WHEN** a valid stage 2 apply is made with `KEYRING` and `GITHUB_REPOSITORY_OWNER` unset, and again with `GITHUB_API_URL=example-api`
- **THEN** it stops with one message that names both settings (the first time) or `GITHUB_API_URL` (the second)
- **AND** it calls neither `gcloud` nor `tofu` and makes no request to the fake GitHub API

#### Scenario: An App's manifest or client ID is missing
- **WHEN** a valid stage 2 apply is made without `config/github/apps/labels.client-id`, and again with `config/github/apps/readonly.json` holding something that is not a manifest
- **THEN** it stops with a message that names `config/github/apps/labels.client-id` (the first time) or `config/github/apps/readonly.json` (the second)
- **AND** it calls neither `gcloud` nor `tofu` and makes no request to the fake GitHub API

#### Scenario: The built image is missing
- **WHEN** a valid stage 2 apply is made with `SIGNIN_IMAGE_LAYOUT` unset, and again with it naming a layout that doesn't hold the image `SIGNIN_IMAGE` names
- **THEN** it stops with a message that names `SIGNIN_IMAGE_LAYOUT` (the first time) or both `SIGNIN_IMAGE_LAYOUT` and the digest `SIGNIN_IMAGE` gives (the second)
- **AND** it calls neither `gcloud` nor `tofu`, makes no request to the fake GitHub API and none to any registry

#### Scenario: Other stages need no GitHub settings
- **WHEN** a valid apply is made with `GITHUB_API_URL`, `GITHUB_REPOSITORY_OWNER` and `SIGNIN_IMAGE_LAYOUT` unset and no `config/github/apps/`
- **THEN** the command exits 0 and the stage was applied

## ADDED Requirements

### Requirement: Apply builds the sign-in image from the checked-out code
The Apply workflow SHALL build the sign-in image (spec `signin-image`) from the checked-out code
before the Google sign-in, as the Plan workflow does, so that `stage apply` gets its digest and
layout from that build only.

#### Scenario: Apply builds the image before signing in
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** exactly one step builds the sign-in image from the checked-out code, as the Plan workflow's step does, after the step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step sets `SIGNIN_IMAGE` or `SIGNIN_IMAGE_LAYOUT` from anything but that build, and no step pushes an image or uses a container tool

### Requirement: Apply pushes the image the agreed plan deploys, before applying
When the plans agree and the new plan creates or updates a Cloud Run service, `stage apply` SHALL,
before OpenTofu applies, push the built image to the seed project's repository the plan names,
with the stage's read-write access only. It SHALL stop, applying and pushing nothing, when the
plan deploys any other image.

#### Scenario: The image is pushed before the stage is applied
- **WHEN** a valid stage 2 apply is made in which both plans create the sign-in service with image `<registry>/example-seed/tackler/signin@<digest>`, `<registry>` being a stand-in Artifact Registry and `<digest>` the digest `SIGNIN_IMAGE` gives, and `SIGNIN_IMAGE_LAYOUT` names the built image's layout
- **THEN** the stage is applied, and before OpenTofu applies, the stand-in registry holds, in repository `example-seed/tackler/signin`, the manifest `<digest>` and every blob it refers to, byte-identical to the layout's
- **AND** every request to the stand-in registry carries the read-write access `ya29.token-rw` as its credential, and none names a tag

#### Scenario: What the repository holds is not uploaded again
- **WHEN** the image is pushed as in "The image is pushed before the stage is applied", but the stand-in registry already holds the base image's layers
- **THEN** no layer the registry already holds is uploaded, and the stage is applied

#### Scenario: Plans that differ push nothing
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but the new plan proposes a change the approved plan doesn't
- **THEN** it is refused for a difference, as for stage `2-workloads`, and no request writes to the stand-in registry

#### Scenario: The plan deploys another image
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but both plans name an image of another digest, and again an image in a repository outside `example-seed`, an image whose path holds a `..` segment, and one whose path holds an empty segment
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads` and names the image the plan deploys and the digest `SIGNIN_IMAGE` gives (the first time) or the image (the others)
- **AND** no request writes to any registry, and the stage is not applied

#### Scenario: The push fails
- **WHEN** the image is pushed as in "The image is pushed before the stage is applied", but the stand-in registry refuses an upload with an error and a message of its own
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads` and the registry's message, and the stage is not applied
- **AND** `ya29.token-rw` appears nowhere in stdout, stderr or `GITHUB_STEP_SUMMARY`

#### Scenario: A plan that deploys no image pushes nothing
- **WHEN** a valid stage 2 apply is made (both plans change a label only), and again a valid apply of stage `1-resman`
- **THEN** the stage is applied, and no request is made to any registry

### Requirement: Apply gives stage 2 the sign-in image's digest as Plan does
Every `tofu` call of `stage apply` that plans SHALL get `signin_image` from `SIGNIN_IMAGE` as
`stage-plan` gives it ("Stage 2 gets the sign-in image's digest as a setting"); a missing value
SHALL stop it before anything is called.

#### Scenario: Stage 2's Apply gets the image's digest
- **WHEN** a valid stage 2 apply is made with `tofu/2-workloads/` declaring `signin_image`, `SIGNIN_IMAGE=sha256:` followed by 64 `a` and `TF_VAR_signin_image=sha256:` followed by 64 `b`
- **THEN** every `tofu` call that plans gets `signin_image` = `sha256:` followed by 64 `a`, and 64 `b` reaches no `tofu` call

#### Scenario: Stage 2's Apply stops without the image's digest
- **WHEN** a valid stage 2 apply is made with `tofu/2-workloads/` declaring `signin_image` and `SIGNIN_IMAGE` unset
- **THEN** it stops with a message that names `SIGNIN_IMAGE`, and calls neither `gcloud` nor `tofu`
