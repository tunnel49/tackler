# stage-apply Specification

## Purpose

Apply one stage from the plan the approver read: in the approver's own run, as the stage's
read-write account, plan again against the live objects and write only when that plan proposes
the same changes as the sealed plan; and the Apply workflow that checks who started it and the
plan ID before it takes any Google credential.

Conventions used in the scenarios below. "A valid apply" is `stage apply 1-resman`, started in a
directory that holds `tofu/1-resman/` with a `main.tf` and the files `plan-id open` (spec
`plan-id`) lays there for an opened sealed plan: the saved plan `plan.tfplan`, the dependency
lock `.terraform.lock.hcl` and a provider binary under `.terraform/providers/`; with the settings
`SEED_PROJECT=example-seed`, `STATE_BUCKET=example-state`,
`STATE_KEY_1_RESMAN=projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/key-1`,
`PLANNED_GENERATION=1700000000000002`, and `GITHUB_STEP_SUMMARY` naming a writable file. In a
valid apply the stage's read-write access (that of
`tackler-resman-rw@example-seed.iam.gserviceaccount.com`) can be obtained and gives the token
`ya29.token-rw`, the state object's generation is `1700000000000002`, OpenTofu succeeds, "the
approved plan" (the saved plan `plan.tfplan`, as OpenTofu shows it) updates `google_folder.units`
by changing its `display_name`, and "the new plan" (the plan Apply makes itself) proposes exactly
the same. The stage is "applied" when OpenTofu has applied a saved plan in `tofu/1-resman/`.
"Stops" means: exit code 1, one line on stderr that starts with `::error::` and names the cause,
nothing applied, nothing written to `GITHUB_STEP_SUMMARY`, and no `tofu/1-resman/fresh.tfplan`
left. "Refused for a difference" means: exit code 1, one line on stderr that starts with
`::error::` and contains `nothing was applied to stage 1-resman`, nothing applied, the
differences on the run page (requirement "A difference is shown by name, never by value"), and no
`tofu/1-resman/fresh.tfplan` left. How the access is obtained, the exact calls, and how the
plans are read and compared are in design.md; the scenarios state only what results.

## Requirements

### Requirement: Apply one stage with `stage apply <stage>`
The command `stage apply <stage>` SHALL apply the stage directory `tofu/<stage>/` of the current
directory from the sealed plan placed there, and exit 0 when the stage was applied. It SHALL take
exactly the two arguments `apply` and a stage, and no flags.

#### Scenario: Plans that agree are applied
- **WHEN** a valid apply is made
- **THEN** the command exits 0
- **AND** the stage was applied exactly once

#### Scenario: Wrong arguments to apply
- **WHEN** the command is run as `stage apply`, `stage apply 1-resman 2-workloads`, `stage apply -auto-approve` or `stage apply --stage=1-resman`
- **THEN** it exits 2 and prints a usage line `usage: stage apply <stage>` on stderr
- **AND** it calls neither `gcloud` nor `tofu` and writes nothing to `GITHUB_STEP_SUMMARY`

### Requirement: Settings and the approved plan are checked before anything is called
Before calling any external command the command SHALL check `SEED_PROJECT`, `STATE_BUCKET`, the
stage's own state key setting `STATE_KEY_<N>_<NAME>`, `PLANNED_GENERATION` and
`GITHUB_STEP_SUMMARY`, the stage, and that the stage holds a saved plan, and SHALL stop naming
every problem it finds. No other stage's key setting is needed.

#### Scenario: Apply settings are missing
- **WHEN** a valid apply is made with both `STATE_KEY_1_RESMAN` and `PLANNED_GENERATION` unset
- **THEN** it stops with one message that names both settings
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: An apply setting is malformed
- **WHEN** a valid apply is made with `PLANNED_GENERATION=latest`, or with `STATE_KEY_1_RESMAN=key-1`, or with `STATE_BUCKET=gs://example-state`
- **THEN** it stops with a message that names the malformed setting
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Only the stage's own key is needed
- **WHEN** a valid apply is made with `STATE_KEY_0_BOOTSTRAP` and `STATE_KEY_2_WORKLOADS` unset
- **THEN** the command exits 0 and the stage was applied
- **AND** nothing that is run names `key-0` or `key-2`

#### Scenario: Unknown stage to apply
- **WHEN** the command is run as `stage apply 3-nothing` where `tofu/3-nothing/` does not exist, or as `stage apply resman`, with valid settings
- **THEN** it stops with a message `unknown stage <stage>` that names the stage
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: No approved plan in the stage
- **WHEN** a valid apply is made but `tofu/1-resman/plan.tfplan` does not exist
- **THEN** it stops with a message that contains `no approved plan for stage 1-resman` and `plan-id open`
- **AND** it calls neither `gcloud` nor `tofu`

### Requirement: Stage 2 is not applied yet
Until Apply gets the GitHub and Gandi access stage `2-workloads` needs, `stage apply 2-workloads`
SHALL stop before any external call, saying that the stage can't be applied yet.

#### Scenario: Stage 2 is refused
- **WHEN** `stage apply 2-workloads` is run with valid settings, `STATE_KEY_2_WORKLOADS` set, and `tofu/2-workloads/` holding a saved plan `plan.tfplan`
- **THEN** it stops with a message that contains `stage 2-workloads can't be applied yet`
- **AND** it calls neither `gcloud` nor `tofu`

### Requirement: Apply uses only the stage's read-write access
The command SHALL read the stage's state and make, read and apply plans with only the read-write
access of `tackler-<name>-rw@<SEED_PROJECT>.iam.gserviceaccount.com`, obtained by the command
from the job's Google Cloud sign-in, and SHALL pass OpenTofu no other Google, GitHub or Gandi
credential. When that access can't be obtained it SHALL stop before reading the state.

#### Scenario: The stage is applied with its read-write access
- **WHEN** a valid apply is made
- **THEN** the state of stage `1-resman` is read, and every OpenTofu step is taken, with only the read-write access of `tackler-resman-rw@example-seed.iam.gserviceaccount.com`
- **AND** no read-only account's access and no other stage's access is obtained

#### Scenario: The job's own credentials don't reach OpenTofu during Apply
- **WHEN** a valid apply is made with `GOOGLE_APPLICATION_CREDENTIALS=/tmp/job-creds.json`, `GOOGLE_OAUTH_ACCESS_TOKEN=ya29.ambient`, `ACTIONS_ID_TOKEN_REQUEST_URL=https://token.example/request`, `ACTIONS_ID_TOKEN_REQUEST_TOKEN=example-request-token`, `GITHUB_TOKEN=ghs_ambient`, `TF_VAR_token_repos=ghs_example` and `GANDI_PERSONAL_ACCESS_TOKEN=example-pat` in its environment
- **THEN** the stage is applied
- **AND** none of `job-creds.json`, `ya29.ambient`, `token.example`, `example-request-token`, `ghs_ambient`, `ghs_example` and `example-pat` reaches OpenTofu, which gets `none` as the token of each of the modules `repos`, `labels` and `planning` and as the Gandi token

#### Scenario: The read-write token is masked and not shown
- **WHEN** a valid apply is made
- **THEN** stdout holds the line `::add-mask::ya29.token-rw`, written before OpenTofu is first run
- **AND** `ya29.token-rw` appears nowhere else in stdout or stderr, nowhere in `GITHUB_STEP_SUMMARY`, and in no argument of any `gcloud` or `tofu` call

#### Scenario: Only the approver's own first run can act as the stage
- **WHEN** a valid apply is made but the read-write access of `tackler-resman-rw@example-seed.iam.gserviceaccount.com` is refused, or obtaining it gives no credential
- **THEN** it stops with a message that contains `can't act as tackler-resman-rw@example-seed.iam.gserviceaccount.com` and `only the approver's own first attempt of Setup · Apply`
- **AND** the stage's state is not read and it calls no `tofu`

### Requirement: Apply goes on only from the state version that was planned
Before OpenTofu runs, the command SHALL compare the current version of the stage's state object
with `PLANNED_GENERATION`, and SHALL stop when they differ, when the state object doesn't exist,
or when its version can't be read.

#### Scenario: The state has changed since the plan
- **WHEN** a valid apply is made but the state object's generation is `1700000000000009`
- **THEN** it stops with a message that contains `the state of stage 1-resman has changed since it was planned` and `run Setup · Plan again`
- **AND** it calls no `tofu`

#### Scenario: The state is gone
- **WHEN** a valid apply is made but stage `1-resman`'s state object `gs://example-state/1-resman/default.tfstate` does not exist
- **THEN** it stops with a message that contains `stage 1-resman has no state`
- **AND** it calls no `tofu`

#### Scenario: The state's version can't be read
- **WHEN** a valid apply is made but reading the state object's generation is denied, or gives something that is not a whole number
- **THEN** it stops with a message that contains `can't read the state of stage 1-resman`
- **AND** it calls no `tofu`

### Requirement: Apply plans again against the live objects with the sealed providers
The command SHALL make its own plan of the stage, reading the live objects, from the checked-out
code in `tofu/<stage>/` with the dependency lock and provider binaries the sealed plan placed
there, without initialising the stage again, and SHALL save it as `tofu/<stage>/fresh.tfplan`.
No setting SHALL turn reading the live objects off.

#### Scenario: The new plan reads the live objects
- **WHEN** a valid apply is made with `TF_CLI_ARGS=-refresh=false` and `TF_CLI_ARGS_plan=-refresh-only` in its environment
- **THEN** the new plan is made with refresh on: its `tofu plan` call has neither `-refresh=false` nor `-refresh-only`
- **AND** no `tofu` call sees a variable whose name starts with `TF_CLI_ARGS`

#### Scenario: The sealed providers are used
- **WHEN** a valid apply is made
- **THEN** every `tofu` call runs in `tofu/1-resman/` and none of them initialises the stage (`init`)
- **AND** afterwards `tofu/1-resman/.terraform.lock.hcl` and every file under `tofu/1-resman/.terraform/` are unchanged

#### Scenario: The new plan fails
- **WHEN** a valid apply is made but OpenTofu's plan exits with a code other than 0 and 2
- **THEN** it stops with a message that contains `tofu plan failed for stage 1-resman`

#### Scenario: A plan can't be read
- **WHEN** a valid apply is made but showing the approved plan, or the new plan, as JSON fails or prints something that is not JSON
- **THEN** it stops with a message that contains `can't read the plan of stage 1-resman`

### Requirement: Plans that propose the same changes agree
The plans SHALL agree when they create, change, replace, import, move or delete the same
objects, change the same attributes of each to the same planned values, and change the same
outputs. What an object held before, and attributes neither plan changes, SHALL NOT count.

#### Scenario: Changes outside Tackler to what the code doesn't set are ignored
- **WHEN** a valid apply is made, and in the new plan `google_folder.units` was read with another `etag` and `update_time` than the state holds, which neither plan changes, and `google_folder.weave`, which neither plan changes, was read with other `labels` than the state holds
- **THEN** the stage is applied

#### Scenario: An empty map where the state had none is ignored
- **WHEN** a valid apply is made, and `google_folder.units` has no `labels` in the state while the live object has an empty `labels` map, and neither plan changes its `labels`
- **THEN** the stage is applied

#### Scenario: Values known only after apply agree
- **WHEN** a valid apply is made and both plans also create `google_folder.audit` with the same `display_name` and an `id` known only after apply
- **THEN** the stage is applied

### Requirement: Plans that propose different changes stop Apply
When the approved plan and the new plan don't agree, the command SHALL apply neither, SHALL
write nothing to the stage's state or objects, and SHALL be refused for a difference.

#### Scenario: The live objects need a change the approver did not see
- **WHEN** a valid apply is made but the new plan also updates `google_folder.weave`
- **THEN** it is refused for a difference

#### Scenario: The live objects no longer need a change the approver saw
- **WHEN** a valid apply is made but the new plan proposes no change at all, because `google_folder.units` already has the code's `display_name`
- **THEN** it is refused for a difference

#### Scenario: An attribute the code sets was changed outside Tackler
- **WHEN** a valid apply is made, and both plans change `google_folder.units`'s `display_name` to the same value, but the new plan also changes its `labels` back to the code's
- **THEN** it is refused for a difference

#### Scenario: Another action on the same object
- **WHEN** a valid apply is made but the new plan replaces `google_folder.units` instead of updating it
- **THEN** it is refused for a difference

#### Scenario: Another planned value
- **WHEN** a valid apply is made but the new plan changes `google_folder.units`'s `display_name` to another value than the approved plan
- **THEN** it is refused for a difference

#### Scenario: Another output change
- **WHEN** a valid apply is made but the new plan also changes the output `folders`
- **THEN** it is refused for a difference

### Requirement: A difference is shown by name, never by value
On a difference, the run page SHALL list each object and output that differs, with its action in
each plan and the names of the attributes that differ, and the message SHALL say what to do
next. No value from either plan, and no text of the new plan, SHALL appear in stdout, stderr or
the run page.

#### Scenario: The run page lists the differences
- **WHEN** a valid apply is made but the new plan replaces `google_folder.units` instead of updating it, and also updates `google_folder.weave` by changing its `labels`
- **THEN** `GITHUB_STEP_SUMMARY` gains a section that starts with the line `## Stage 1-resman: not applied`
- **AND** that section names `google_folder.units` with `update` as the approved plan's action and `replace` as the new plan's, and names `google_folder.weave` with no action in the approved plan, `update` in the new plan, and the attribute `labels`

#### Scenario: No value is shown
- **WHEN** a valid apply is made but the plans change `google_folder.units`'s `display_name` to `value-approved` and to `value-live`, its `labels` hold `label-live` only in the new plan, the new plan changes the output `folders` to `output-live`, and the new plan's text that OpenTofu prints holds `plan-text-live`
- **THEN** it is refused for a difference and the section names the attributes `display_name` and `labels` and the output `folders`
- **AND** none of `value-approved`, `value-live`, `label-live`, `output-live` and `plan-text-live` appears in stdout, stderr or `GITHUB_STEP_SUMMARY`

#### Scenario: The message says what to do next
- **WHEN** a valid apply is refused for a difference
- **THEN** the message contains `Setup · Plan` and `Setup · Apply`
- **AND** none of stdout, stderr and `GITHUB_STEP_SUMMARY` contains `undo them`, `keep them` or `Changes made outside Tackler`

### Requirement: Apply applies its own plan, never the sealed one
When the plans agree the command SHALL apply the new plan, `tofu/<stage>/fresh.tfplan`, holding
OpenTofu's state lock while it writes, SHALL NOT apply the sealed plan, and SHALL append a section
to the run page that says the stage was applied.

#### Scenario: The new plan is what is applied
- **WHEN** a valid apply is made
- **THEN** OpenTofu applied `fresh.tfplan` in `tofu/1-resman/` once, and never `plan.tfplan`

#### Scenario: The state lock is held
- **WHEN** a valid apply is made with `TF_CLI_ARGS_apply=-lock=false` in its environment
- **THEN** no `tofu` call has the argument `-lock=false` and none sees a variable whose name starts with `TF_CLI_ARGS`

#### Scenario: The run page says the stage was applied
- **WHEN** a valid apply is made and `GITHUB_STEP_SUMMARY` already holds text
- **THEN** that text is kept, followed by a section that starts with the line `## Stage 1-resman: applied`

### Requirement: A failed apply says what was done
When OpenTofu's apply of the new plan fails, the command SHALL stop with a message that says the
apply of the stage failed and that the state records what was done, and SHALL pass OpenTofu's
own output through.

#### Scenario: The apply fails
- **WHEN** a valid apply is made but OpenTofu's apply exits 1, printing `Error: example failure` on stderr
- **THEN** the command exits 1 and stderr holds a line that starts with `::error::` and contains `tofu apply failed for stage 1-resman` and `the state records what was done`
- **AND** stderr also holds `Error: example failure`

### Requirement: The state and plans are encrypted with the stage's key
Every `tofu` call SHALL get the encryption configuration `stage-plan` gives, with the stage's own
key from `STATE_KEY_<N>_<NAME>`, replacing any the caller set.

#### Scenario: Apply's encryption uses the stage's key
- **WHEN** a valid apply is made with `TF_ENCRYPTION` set to a configuration with an `unencrypted` method
- **THEN** every `tofu` call's `TF_ENCRYPTION` is exactly the configuration `stage-plan`'s design gives (Decision "Encryption"), with `kms_encryption_key = "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/key-1"`

### Requirement: People read "stage", never "root", in Apply's text
Text `stage apply` writes itself SHALL NOT contain the word `root` and SHALL NOT point at main's
options for changes made outside Tackler or at a drift check.

#### Scenario: No "root" in Apply's text
- **WHEN** any of the runs of `stage apply` in this spec is made, with fakes whose own output does not contain `root` or `drift`
- **THEN** none of stdout, stderr and `GITHUB_STEP_SUMMARY` contains `root` (any case), `drift` (any case), `undo them`, `keep them` or `Changes made outside Tackler`

### Requirement: The Apply workflow only runs the commands
`.github/workflows/apply.yaml` SHALL start only by hand with a plan ID, with no `if:`, no GitHub
App or Gandi token and no secret. In environment `apply` and concurrency group `tackler-state`
it SHALL check the operator, check the plan ID, fetch and open the sealed plan, and only then
sign in to Google once and run `stage apply` once.

#### Scenario: Apply starts by hand with a plan ID
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** its `on:` holds `workflow_dispatch` and nothing else, with exactly one input, `plan`, which is required
- **AND** no line's key is `if:`, and its `name:` is `"Setup · Apply"`

#### Scenario: Apply's workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case)
- **AND** the workflow's only permission is `contents: read`, and the job's only permissions are `contents: read`, `actions: read` and `id-token: write`

#### Scenario: Apply's steps run in order
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** after the checkout and the toolchain, its steps are, in this order and each exactly once: a step whose `run:` contains `require-operator`; one whose `run:` contains `plan-id check-run`; one that uses `actions/download-artifact`, pinned by commit hash, fetching artifact `plan` of the run `plan-id check-run` reported into a directory under the runner's temporary directory; one whose `run:` contains `plan-id open` with that directory; one that uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`; and one whose `run:` contains `stage apply`
- **AND** no `run:` contains `tofu `

#### Scenario: The plan ID never reaches a shell line
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** no step's `run:` contains `${{`, and the steps that run `plan-id check-run` and `plan-id open` get `PLAN_ID` from `inputs.plan` through `env:`

#### Scenario: Apply is told the stage by the opened plan
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the step that runs `stage apply` takes the stage and `PLANNED_GENERATION` through `env:` from the outputs `stage` and `state-generation` of the step that runs `plan-id open`

#### Scenario: Plan and Apply never run at the same time
- **WHEN** `.github/workflows/apply.yaml` and `.github/workflows/plan.yaml` are read as text
- **THEN** both have concurrency group `tackler-state` with `cancel-in-progress: false`, and the Apply job has `environment: apply`

#### Scenario: Apply gets the same inputs as Plan
- **WHEN** `.github/workflows/apply.yaml` and `.github/workflows/plan.yaml` are read as text
- **THEN** the step that runs `stage apply` sets from repository variables (`vars.`) exactly the settings that the step that runs `stage plan-run` sets from them, each from the same variable
