# stage-apply Specification

## Purpose

Apply one stage from the plan the approver read: in the approver's own run, as the stage's
read-write account, plan again against the live objects and write only when that plan proposes
the same changes as the sealed plan; and the Apply workflow that checks who started it and the
plan ID before it takes any Google credential. For stage `2-github`, Apply obtains the
module credentials itself: read access for planning, write access only for the modules the
approved plan changes and only after the plans agree, and it revokes every GitHub token it made.

Conventions used in the scenarios below. "A valid apply" is `stage apply 2-project-factory`, started in a
directory that holds `tofu/2-project-factory/` with a `main.tf` and the files `plan-id open` (spec
`plan-id`) lays there for an opened sealed plan (the saved plan `plan.tfplan`), and the stage's
committed dependency lock `.terraform.lock.hcl`; with the settings
`SEED_PROJECT=example-seed`, `STATE_BUCKET=example-state`,
`KEYRING=projects/example-seed/locations/europe-north1/keyRings/example-ring`,
`PLANNED_GENERATION=1700000000000002`, and `GITHUB_STEP_SUMMARY` naming a writable file. In a
valid apply the stage's read-write access (that of
`tackler-project-factory-rw@example-seed.iam.gserviceaccount.com`) can be obtained and gives the token
`ya29.token-rw`, the state object's generation is `1700000000000002`, the key ring, listed with the job's own sign-in, holds `key-0`, `key-1`, `key-pf`, `key-2`, `key-weave` labelled `tackler-role=state-0-org-setup`, `state-1-resman` (stage 1's key, which stage 0 makes until tackler#176), `state-2-project-factory`, `state-2-github`, `state-3-weave`, and `app-readonly`, `app-repos`, `app-labels`, `app-planning` labelled `tackler-role=app-<role>`, unless the scenario says otherwise (stage `0-bootstrap`'s key is `…/keyRings/example-ring/cryptoKeys/key-0`, `2-project-factory`'s `…/key-pf`, `2-github`'s `…/key-2`), OpenTofu succeeds, "the
approved plan" (the saved plan `plan.tfplan`, as OpenTofu shows it) updates `google_folder.units`
by changing its `display_name`, and "the new plan" (the plan Apply makes itself) proposes exactly
the same. The stage is "applied" when OpenTofu has applied a saved plan in `tofu/2-project-factory/`.
Every stage's `state-place.json` names the bucket labelled `tackler-role=example-state`
(`example-state`), the stage's name as the prefix and the accounts `tackler-<name>`, unless the
scenario says otherwise.
"Stops" means: exit code 1, one line on stderr that starts with `::error::` and names the cause,
nothing applied, nothing written to `GITHUB_STEP_SUMMARY`, and no `tofu/2-project-factory/fresh.tfplan`
left. "Refused for a difference" means: exit code 1, one line on stderr that starts with
`::error::` and contains `nothing was applied to stage 2-project-factory`, nothing applied, the
differences on the run page (requirement "A difference is shown by name, never by value"), and no
`tofu/2-project-factory/fresh.tfplan` left. How the access is obtained, the exact calls, and how the
plans are read and compared are in design.md; the scenarios state only what results.

"A valid stage 2 apply" is `stage apply 2-github`, made as a valid apply but for stage
`2-github`: started in a directory that holds `tofu/2-github/` (a `main.tf` and the files
`plan-id open` lays there) and `config/github/apps/` with main's App manifests `readonly.json`,
`repos.json`, `labels.json` and `planning.json` and, beside each, its client ID
`<role>.client-id` holding `Iv-<role>`; with the valid apply's settings and
`PLANNED_GENERATION=1700000000000003`,
`GITHUB_REPOSITORY_OWNER=tunnel49`, `GITHUB_API_URL` naming the fake GitHub API,
`SIGNIN_IMAGE` naming a built sign-in image by its digest (`sha256:` followed by 64 hexadecimal
digits) and `SIGNIN_IMAGE_LAYOUT` a layout holding that image (spec `signin-image`). In it the
read-write access of `tackler-github-rw@example-seed.iam.gserviceaccount.com` gives
`ya29.token-rw`; the state object's generation is `1700000000000003`; the key ring holds, for
each App role `readonly`, `repos`, `labels` and `planning`, one key labelled
`tackler-role=app-<role>`, with which Cloud KMS signs; the fake GitHub API has each App its
manifest names (`t49-tackler-plan`, `-repos`, `-labels`, `-tracking`) installed on `tunnel49`, accepts an App's login only when Cloud KMS
signed it with that App's key, and makes a token only for permissions the App has; and the
approved plan and the new plan both update `module.labels.github_label.bug` (its `color`), so
the approved plan changes the module `labels`; the sealed plan left out no module, unless the
scenario says otherwise (a sealed plan that left modules out holds, among the files `plan-id
open` lays, the Plan run's record of them and why). "A read token for
`<module>`" is a token the fake GitHub API made for `t49-tackler-plan` with exactly the
permissions of `<module>`'s manifest, each as `read`; "a write token for `<module>`" is one it
made for the App `<module>`'s manifest names with exactly that manifest's permissions. "The module
credentials" are every token the run made. A module's credential "reaches OpenTofu as its
token" when OpenTofu gets it as that module's token.
Where a scenario applies the repository's own `tofu/2-github/`, the run also has the settings
that stage declares beyond a valid stage 2 apply's: `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C` and
`SEED_PROJECT_NUMBER=123456789012`.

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
- **WHEN** the command is run as `stage apply`, `stage apply 2-project-factory 2-github`, `stage apply -auto-approve` or `stage apply --stage=2-project-factory`
- **THEN** it exits 2 and prints a usage line `usage: stage apply <stage>` on stderr
- **AND** it calls neither `gcloud` nor `tofu` and writes nothing to `GITHUB_STEP_SUMMARY`

### Requirement: Apply uses only the stage's read-write access
The command SHALL read the stage's state and make, read and apply plans with only the read-write
access of the `-rw` account its state place names (spec `state-move`), obtained by the command
from the job's Google Cloud sign-in, and SHALL pass OpenTofu no other Google credential, and no
GitHub credential but the module credentials stage `2-github` gets. When that access
can't be obtained it SHALL stop before reading the state.

#### Scenario: The stage is applied with its read-write access
- **WHEN** a valid apply is made
- **THEN** the state of stage `2-project-factory` is read, and every OpenTofu step is taken, with only the read-write access of `tackler-project-factory-rw@example-seed.iam.gserviceaccount.com`
- **AND** no read-only account's access and no other stage's access is obtained

#### Scenario: The job's own credentials don't reach OpenTofu during Apply
- **WHEN** a valid apply is made with `GOOGLE_APPLICATION_CREDENTIALS=/tmp/job-creds.json`, `GOOGLE_OAUTH_ACCESS_TOKEN=ya29.ambient`, `ACTIONS_ID_TOKEN_REQUEST_URL=https://token.example/request`, `ACTIONS_ID_TOKEN_REQUEST_TOKEN=example-request-token`, `GITHUB_TOKEN=ghs_ambient`, `TF_VAR_token_repos=ghs_example` and `GANDI_PERSONAL_ACCESS_TOKEN=example-pat` in its environment
- **THEN** the stage is applied
- **AND** none of `job-creds.json`, `ya29.ambient`, `token.example`, `example-request-token`, `ghs_ambient`, `ghs_example` and `example-pat` reaches OpenTofu, which gets `none` as the token of each of the modules `repos`, `labels` and `planning`

#### Scenario: The read-write token is masked and not shown
- **WHEN** a valid apply is made
- **THEN** stdout holds the line `::add-mask::ya29.token-rw`, written before OpenTofu is first run
- **AND** `ya29.token-rw` appears nowhere else in stdout or stderr, nowhere in `GITHUB_STEP_SUMMARY`, and in no argument of any `gcloud` or `tofu` call

#### Scenario: Only the approver's own first run can act as the stage
- **WHEN** a valid apply is made but the read-write access of `tackler-project-factory-rw@example-seed.iam.gserviceaccount.com` is refused, or obtaining it gives no credential
- **THEN** it stops with a message that contains `can't act as tackler-project-factory-rw@example-seed.iam.gserviceaccount.com` and `only the approver's own first attempt of Setup · Apply`
- **AND** the stage's state is not read and it calls no `tofu`

#### Scenario: Stage 2 is applied with its read-write access
- **WHEN** a valid stage 2 apply is made
- **THEN** the state of stage `2-github` is read, and every OpenTofu step is taken, with only the read-write access of `tackler-github-rw@example-seed.iam.gserviceaccount.com` as Google credential

### Requirement: Apply goes on only from the state version that was planned
Before OpenTofu runs, the command SHALL compare the current version of the stage's state object
with `PLANNED_GENERATION`, and SHALL stop when they differ, when the state object doesn't exist,
or when its version can't be read.

#### Scenario: The state has changed since the plan
- **WHEN** a valid apply is made but the state object's generation is `1700000000000009`
- **THEN** it stops with a message that contains `the state of stage 2-project-factory has changed since it was planned` and `run Setup · Plan again`
- **AND** it calls no `tofu`

#### Scenario: The state is gone
- **WHEN** a valid apply is made but stage `2-project-factory`'s state object `gs://example-state/2-project-factory/default.tfstate` does not exist
- **THEN** it stops with a message that contains `stage 2-project-factory has no state`
- **AND** it calls no `tofu`

#### Scenario: The state's version can't be read
- **WHEN** a valid apply is made but reading the state object's generation is denied, or gives something that is not a whole number
- **THEN** it stops with a message that contains `can't read the state of stage 2-project-factory`
- **AND** it calls no `tofu`

### Requirement: Apply plans again against the live objects with providers it fetches itself
The command SHALL make its own plan of the stage, reading the live objects, from the checked-out
code in `tofu/<stage>/`, and SHALL save it as `tofu/<stage>/fresh.tfplan`. It SHALL first
initialise the stage with only the providers the committed dependency lock names, before any
other use of OpenTofu. No setting SHALL turn reading the live objects off.

#### Scenario: The new plan reads the live objects
- **WHEN** a valid apply is made with `TF_CLI_ARGS=-refresh=false` and `TF_CLI_ARGS_plan=-refresh-only` in its environment
- **THEN** the new plan is made with refresh on: its `tofu plan` call has neither `-refresh=false` nor `-refresh-only`
- **AND** no `tofu` call sees a variable whose name starts with `TF_CLI_ARGS`

#### Scenario: Apply fetches the providers the committed lock names
- **WHEN** a valid apply is made
- **THEN** the first `tofu` call initialises the stage (`init`) at its state's place, refusing to change the dependency lock, and no other `tofu` call does
- **AND** every `tofu` call runs in `tofu/2-project-factory/`, and afterwards `tofu/2-project-factory/.terraform.lock.hcl` is unchanged

#### Scenario: A provider the committed lock doesn't name stops Apply
- **WHEN** a valid apply is made but initialising the stage fails with `Error: Provider dependency changes detected`
- **THEN** it stops with a message that contains that error and `nothing was applied to stage 2-project-factory`, and makes no other `tofu` call

#### Scenario: The new plan fails
- **WHEN** a valid apply is made but OpenTofu's plan exits with a code other than 0 and 2
- **THEN** it stops with a message that contains `tofu plan failed for stage 2-project-factory`

#### Scenario: A plan can't be read
- **WHEN** a valid apply is made but showing the approved plan, or the new plan, as JSON fails or prints something that is not JSON
- **THEN** it stops with a message that contains `can't read the plan of stage 2-project-factory`

### Requirement: Plans that propose the same changes agree
The plans SHALL agree when they create, change, replace, move or delete the same objects, change
the same attributes of each to the same planned values, and change the same outputs. What an
object held before, and attributes neither plan changes, SHALL NOT count. A sealed import
(spec `stage-import`) counts as agreeing with the new plan's import of it; any other import never
reaches the comparison (requirement "Apply adopts only the sealed imports").

#### Scenario: Changes outside Tackler to what the code doesn't set are ignored
- **WHEN** a valid apply is made, and in the new plan `google_folder.units` was read with another `etag` and `update_time` than the state holds, which neither plan changes, and `google_folder.weave`, which neither plan changes, was read with other `labels` than the state holds
- **THEN** the stage is applied

#### Scenario: An empty map where the state had none is ignored
- **WHEN** a valid apply is made, and `google_folder.units` has no `labels` in the state while the live object has an empty `labels` map, and neither plan changes its `labels`
- **THEN** the stage is applied

#### Scenario: Values known only after apply agree
- **WHEN** a valid apply is made and both plans also create `google_folder.audit` with the same `display_name` and an `id` known only after apply
- **THEN** the stage is applied

#### Scenario: A sealed import agrees with the import that makes it
- **WHEN** a valid apply is made given the sealed import `google_folder.audit` with its block and description (spec `stage-import`), the approved plan proposing no change to `google_folder.audit` and the new plan importing it with `folders/456`, reading exactly the described object, and changing nothing else about it
- **THEN** the stage is applied

### Requirement: Plans that propose different changes stop Apply
When the approved plan and the new plan don't agree, the command SHALL apply neither, SHALL
change no live object, SHALL record the live objects it read in the stage's state (with the
access its new plan used, and nothing else but the untaint made before the new plan, spec
`stage-untaint`), and SHALL be refused for a difference, saying whether the state now records
the live objects. No other stop of Apply SHALL write to the state.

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

#### Scenario: The state records the live objects
- **WHEN** a valid stage 2 apply is made, the approved plan also holding no change to `google_cloud_run_v2_service.tackler`, but the new plan also updates its `template`
- **THEN** it is refused for a difference, and the live objects were recorded in stage `2-github`'s state once, with the stage's read-write access and a read token for each module, after the new plan
- **AND** no write token is made, and the message contains `nothing live was changed`, `the state of stage 2-github now records the live objects` and `Setup · Plan`

#### Scenario: Recording the live objects fails
- **WHEN** a valid apply is made but the new plan also updates `google_folder.weave`, and recording the live objects fails, OpenTofu printing `Error: example failure` on standard error
- **THEN** the command exits 1 with one line on stderr that starts with `::error::` and contains `nothing was applied to stage 2-project-factory`, `the state may not have been updated` and `Error: example failure`
- **AND** nothing is applied

#### Scenario: Other stops record nothing
- **WHEN** a valid apply is made but the state object's generation is `1700000000000009`, again but OpenTofu's plan exits 1, and again but the new plan also imports `google_folder.audit`
- **THEN** each time it stops and the live objects are not recorded in the state

#### Scenario: The live objects are recorded after an untaint
- **WHEN** an untaint apply (spec `stage-untaint`) is made but the new plan also updates `module.labels.github_label.this["tackler/bug"]`
- **THEN** it is refused for a difference, and the live objects were recorded in the state after the untaint
- **AND** the message contains `google_cloud_run_v2_service.tackler was untainted` and `the state of stage 2-github now records the live objects`

### Requirement: A difference is shown by name, never by value
On a difference, the run page and the log SHALL each list each object and output that differs,
with its action in each plan and the names of the attributes that differ, and the message SHALL
say what to do next. No value from either plan, and no text of the new plan, SHALL appear in
stdout, stderr or the run page.

#### Scenario: The run page lists the differences
- **WHEN** a valid apply is made but the new plan replaces `google_folder.units` instead of updating it, and also updates `google_folder.weave` by changing its `labels`
- **THEN** `GITHUB_STEP_SUMMARY` gains a section that starts with the line `## Stage 2-project-factory: not applied`
- **AND** that section names `google_folder.units` with `update` as the approved plan's action and `replace` as the new plan's, and names `google_folder.weave` with no action in the approved plan, `update` in the new plan, and the attribute `labels`

#### Scenario: The log lists the differences
- **WHEN** a valid apply is made but the new plan replaces `google_folder.units` instead of updating it, and also updates `google_folder.weave` by changing its `labels`
- **THEN** stderr holds, before its `::error::` line, a line that names `google_folder.units` with `update` before `replace`, and a line that names `google_folder.weave` with `update` and `labels`

#### Scenario: No value is shown
- **WHEN** a valid apply is made but the plans change `google_folder.units`'s `display_name` to `value-approved` and to `value-live`, its `labels` hold `label-live` only in the new plan, the new plan changes the output `folders` to `output-live`, and the new plan's text that OpenTofu prints holds `plan-text-live`
- **THEN** it is refused for a difference and the section names the attributes `display_name` and `labels` and the output `folders`
- **AND** none of `value-approved`, `value-live`, `label-live`, `output-live` and `plan-text-live` appears in stdout, stderr or `GITHUB_STEP_SUMMARY`

#### Scenario: The message says what to do next
- **WHEN** a valid apply is refused for a difference
- **THEN** the message contains `Setup · Plan` and `Setup · Apply`, and neither it nor the run page says to start Setup · Apply again with the same plan ID
- **AND** none of stdout, stderr and `GITHUB_STEP_SUMMARY` contains `undo them`, `keep them` or `Changes made outside Tackler`

### Requirement: Apply applies its own plan, never the sealed one
When the plans agree the command SHALL apply the new plan, `tofu/<stage>/fresh.tfplan`, holding
OpenTofu's state lock while it writes, SHALL NOT apply the sealed plan, and SHALL append a section
to the run page that says the stage was applied.

#### Scenario: The new plan is what is applied
- **WHEN** a valid apply is made
- **THEN** OpenTofu applied `fresh.tfplan` in `tofu/2-project-factory/` once, and never `plan.tfplan`

#### Scenario: The state lock is held
- **WHEN** a valid apply is made with `TF_CLI_ARGS_apply=-lock=false` in its environment
- **THEN** no `tofu` call has the argument `-lock=false` and none sees a variable whose name starts with `TF_CLI_ARGS`

#### Scenario: The run page says the stage was applied
- **WHEN** a valid apply is made and `GITHUB_STEP_SUMMARY` already holds text
- **THEN** that text is kept, followed by a section that starts with the line `## Stage 2-project-factory: applied`

### Requirement: A failed apply says what was done
When OpenTofu's apply of the new plan fails, the command SHALL stop with a message that says the
apply of the stage failed and that the state records what was done, and SHALL pass OpenTofu's
own output through.

#### Scenario: The apply fails
- **WHEN** a valid apply is made but OpenTofu's apply exits 1, printing `Error: example failure` on stderr
- **THEN** the command exits 1 and stderr holds a line that starts with `::error::` and contains `tofu apply failed for stage 2-project-factory` and `the state records what was done`
- **AND** stderr also holds `Error: example failure`

### Requirement: The state and plans are encrypted with the stage's key
Every `tofu` call SHALL get the encryption configuration `stage-plan` gives, with the stage's own
key found on the key ring by its label `tackler-role=state-<stage>`, replacing any the caller
set.

#### Scenario: Apply's encryption uses the stage's key
- **WHEN** a valid apply is made with `TF_ENCRYPTION` set to a configuration with an `unencrypted` method
- **THEN** every `tofu` call's `TF_ENCRYPTION` is exactly the configuration `stage-plan`'s design gives (Decision "Encryption"), with `kms_encryption_key = "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/key-pf"`

### Requirement: People read "stage", never "root", in Apply's text
Text `stage apply` writes itself SHALL NOT contain the word `root` and SHALL NOT point at main's
options for changes made outside Tackler or at a drift check.

#### Scenario: No "root" in Apply's text
- **WHEN** any of the runs of `stage apply` in this spec is made, with fakes whose own output does not contain `root` or `drift`
- **THEN** none of stdout, stderr and `GITHUB_STEP_SUMMARY` contains `root` (any case), `drift` (any case), `undo them`, `keep them` or `Changes made outside Tackler`

### Requirement: The Apply workflow only runs the commands
`.github/workflows/apply.yaml` SHALL start only by hand with a plan ID and have one job, `apply`, with no `if:`, no secret
and no step that obtains a GitHub or Gandi credential: only `stage apply` obtains them. The job,
in environment `apply` and concurrency group `tackler-state`, SHALL check the operator,
check the plan ID, fetch and open the sealed plan, and only then sign in to Google once and run
`stage apply` once.

#### Scenario: Apply starts by hand with a plan ID
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** its `on:` holds `workflow_dispatch` and nothing else, with exactly one input, `plan`, which is required
- **AND** no line's key is `if:`, and its `name:` is `"Setup · Apply"`

#### Scenario: Apply's workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), and the only actions its steps use are `actions/checkout`, `./.github/actions/install-toolchain`, `actions/download-artifact` and `google-github-actions/auth`
- **AND** the workflow's only permission is `contents: read`, the job `apply`'s only permissions are `contents: read`, `actions: read` and `id-token: write`, and no other block sets permissions

#### Scenario: Apply's steps run in order
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the job `apply`'s steps are, after the checkout and the toolchain, and other than the ones that build Tackler's GitHub provider and the sign-in image, in this order and each exactly once: a step whose `run:` contains `require-operator`; one whose `run:` contains `plan-id check-run`; one that uses `actions/download-artifact`, pinned by commit hash, fetching artifact `plan` of the run `plan-id check-run` reported into a directory under the runner's temporary directory; one whose `run:` contains `plan-id open` with that directory; the two that get the settings from the branch `environment`; one that uses `google-github-actions/auth`, pinned by commit hash, with no `service_account`; and one whose `run:` contains `stage apply`
- **AND** the workflow has no other job, and no `run:` in it contains `tofu `

#### Scenario: The plan ID never reaches a shell line
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** no step's `run:` contains `${{`, and the steps that run `plan-id check-run` and `plan-id open` get `PLAN_ID` from `inputs.plan` through `env:`

#### Scenario: Apply is told the stage by the opened plan
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** the step that runs `stage apply` takes the stage and `PLANNED_GENERATION` through `env:` from the outputs `stage` and `state-generation` of the step that runs `plan-id open`
- **AND** it takes nothing from the output `modules`

#### Scenario: Plan and Apply never run at the same time
- **WHEN** `.github/workflows/apply.yaml` and `.github/workflows/plan.yaml` are read as text
- **THEN** Plan's workflow has, for a run on `main`, concurrency group `tackler-state`, and for a run on another branch a group that holds the run's own number and so no other run, with `cancel-in-progress: false` and `queue: max`, and Apply's job `apply` has concurrency group `tackler-state` with `cancel-in-progress: false`, `queue: max` and `environment: apply`
- **AND** Apply has no other concurrency group, at the workflow's level or in another job

### Requirement: Stage 2's settings are checked before anything is called
For stage `2-github` the command SHALL also check, before any external call and in the same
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

### Requirement: Stage 2 is applied with a credential for each module
`stage apply 2-github` SHALL verify and apply the stage as for any stage, making the new plan
with read access for every module that has a GitHub credential (`repos`, `labels`,
`planning`) and applying with write access for the modules the approved plan changes and
read access for the others.

#### Scenario: Stage 2 is applied
- **WHEN** a valid stage 2 apply is made
- **THEN** the command exits 0 and stage `2-github` was applied exactly once
- **AND** `GITHUB_STEP_SUMMARY` ends with a section that starts with the line `## Stage 2-github: applied`

#### Scenario: The new plan reads every module with read access
- **WHEN** a valid stage 2 apply is made
- **THEN** OpenTofu made the new plan with a read token for `repos`, one for `labels` and one for `planning`, each reaching OpenTofu as that module's token

#### Scenario: Changed modules are applied with write access
- **WHEN** a valid stage 2 apply is made
- **THEN** OpenTofu applied with a write token for `labels` as the `labels` module's token
- **AND** with the same read tokens for `repos` and `planning` as the new plan was made with

### Requirement: Write access only for the modules the approved plan changes, after the plans agree
Write access SHALL be given only to modules the approved plan (the sealed plan the approver read)
changes, and only after the plans agree. No argument, setting or inherited value SHALL widen it.

#### Scenario: Nothing set when Apply starts widens write access
- **WHEN** a valid stage 2 apply is made in which both plans change only `module.labels.github_label.bug`, with `MODULES=repos,labels,planning`, `PLANNED_MODULES=repos` and `TF_VAR_token_repos=ghs_example` in its environment
- **THEN** the stage is applied, and the only write token made is one for `labels`
- **AND** no token of `t49-tackler-repos` or `t49-tackler-tracking` is made, and OpenTofu applied with read tokens for `repos` and `planning`

#### Scenario: A plan that changes no credentialed module gives no write access
- **WHEN** a valid stage 2 apply is made in which both plans change only `module.unit["weave"].module.project["example"].google_project.this`, and again in which both change only the output `units`
- **THEN** each time the stage is applied and no write token is made

#### Scenario: A plan that changes projects and labels gives write access to labels only
- **WHEN** a valid stage 2 apply is made in which both plans create `module.unit["weave"].module.project["example"].google_project.this` and update `module.labels.github_label.this["tackler/tackler:smoke"]`
- **THEN** the stage is applied, and the only write token made is one for `labels`

#### Scenario: Plans that differ give no write access
- **WHEN** a valid stage 2 apply is made but the new plan also updates `module.repos.github_repository.loom`
- **THEN** it is refused for a difference
- **AND** no write token is made

### Requirement: A module's credential reaches only that module
Each module credential SHALL reach OpenTofu only as its own module's token. No other GitHub or
Gandi credential SHALL reach OpenTofu, whatever the environment holds.

#### Scenario: Each credential reaches one module only
- **WHEN** a valid stage 2 apply is made with `GITHUB_TOKEN=ghs_ambient`, `GH_TOKEN=gho_ambient`, `TF_VAR_token_org=ghs_org` and `GANDI_PERSONAL_ACCESS_TOKEN=example-pat` in its environment
- **THEN** in every `tofu` call each module credential that reaches OpenTofu does so only as one module's token, and as no other variable
- **AND** none of `ghs_ambient`, `gho_ambient`, `ghs_org` and `example-pat` reaches OpenTofu

#### Scenario: Stages 0 and 1 get no module credential
- **WHEN** a valid apply is made with `KEYRING` set as in a valid stage 2 apply, `GITHUB_REPOSITORY_OWNER=tunnel49` and `GITHUB_API_URL` naming the fake GitHub API
- **THEN** the stage is applied, the fake GitHub API gets no request, no key is used to sign and no secret is read
- **AND** OpenTofu gets `none` as the token of each of the modules `repos`, `labels` and `planning`

### Requirement: App keys stay in Cloud KMS
The command SHALL get every App token with a login that Cloud KMS signs with the App's own key,
found in `KEYRING` by its label `tackler-role=app-<role>`, and SHALL NOT fetch, read or hold an
App's private key or any secret.

#### Scenario: Each App's login is signed by its own key
- **WHEN** a valid stage 2 apply is made in which the key labelled `tackler-role=app-labels` is named `t49-lab3ls` and the one labelled `tackler-role=app-readonly` is named `t49-r3adon`
- **THEN** every token the fake GitHub API made for `t49-tackler-plan` was asked for with a login signed with `t49-r3adon`, and the token for `t49-tackler-labels` with a login signed with `t49-lab3ls`
- **AND** no key is used to sign for another App, and no secret is read

#### Scenario: No private key reaches the job
- **WHEN** a valid stage 2 apply is made
- **THEN** no argument or environment of any `gcloud` or `tofu` call, and no file under the working directory afterwards, contains `PRIVATE KEY`
- **AND** the only Cloud KMS operations used are finding the keys and signing

### Requirement: Module credentials never show
The command SHALL ask the runner to mask each module credential and each App login before
anything could print it, and SHALL NOT print, write or pass on a command line any of them.

#### Scenario: Module credentials are masked and not shown
- **WHEN** a valid stage 2 apply is made
- **THEN** stdout holds a line `::add-mask::<credential>` for each module credential, written before the first `tofu` call that gets it
- **AND** no module credential appears anywhere else in stdout or stderr, in `GITHUB_STEP_SUMMARY`, in any argument of a `gcloud` or `tofu` call, or in any file under the working directory afterwards

#### Scenario: Module credentials are not shown when Apply fails
- **WHEN** a valid stage 2 apply is made but OpenTofu's apply exits 1, and again but the new plan also updates `module.repos.github_repository.loom`
- **THEN** each time no module credential appears in stdout (except its `::add-mask::` line), stderr or `GITHUB_STEP_SUMMARY`

### Requirement: Every GitHub token the run made is revoked
Before it exits, the command SHALL ask GitHub to revoke every token it made, whatever the outcome.
A token that can't be revoked SHALL be reported as a warning that does not show it, and SHALL NOT
change the outcome.

#### Scenario: Tokens are revoked after an apply
- **WHEN** a valid stage 2 apply is made
- **THEN** each token the fake GitHub API made was revoked exactly once, with the token itself

#### Scenario: Tokens are revoked when the plans differ
- **WHEN** a valid stage 2 apply is made but the new plan also updates `module.repos.github_repository.loom`
- **THEN** it is refused for a difference and each token the fake GitHub API made was revoked

#### Scenario: Tokens are revoked when the apply fails
- **WHEN** a valid stage 2 apply is made but OpenTofu's apply exits 1
- **THEN** the command exits 1 and each token the fake GitHub API made was revoked

#### Scenario: A token that can't be revoked is a warning
- **WHEN** a valid stage 2 apply is made but the fake GitHub API answers every revocation with status 500
- **THEN** the command exits 0 and the stage is applied
- **AND** stderr holds a line that starts with `::warning::` and contains `could not be revoked` and `expires within the hour`, and no token appears in it

### Requirement: A credential that can't be obtained stops Apply with the upstream reason
When a credential a module needs can't be obtained, the command SHALL stop before applying, with a message that names the module and holds GitHub's or Google's reason, and shows no credential or secret.

#### Scenario: A read credential can't be obtained
- **WHEN** a valid stage 2 apply is made but the fake GitHub API refuses the read token for `planning` with status 422 and the body `example-refusal`
- **THEN** it stops with a message that contains `can't get read access for module planning` and `example-refusal`
- **AND** the new plan is not made and nothing is applied

#### Scenario: A write credential can't be obtained
- **WHEN** a valid stage 2 apply is made but the fake GitHub API refuses the write token for `labels`
- **THEN** the command exits 1 with one line on stderr that starts with `::error::` and contains `can't get write access for module labels` and `nothing was applied to stage 2-github`
- **AND** nothing is applied, `GITHUB_STEP_SUMMARY` gains no section, and each token the fake GitHub API made was revoked

#### Scenario: An App's login can't be signed
- **WHEN** a valid stage 2 apply is made but the key ring holds no key labelled `tackler-role=app-labels`, and again but it holds two, and again but Cloud KMS refuses to sign with it
- **THEN** each time the command exits 1 with a message that contains `can't get write access for module labels`, and nothing is applied

### Requirement: The run page names the modules given write access
For stage `2-github`, once the plans agree and every credential is obtained, and before
OpenTofu applies, the command SHALL append a section to the run page naming the modules given
write access and those given read access only.

#### Scenario: The run page lists write access
- **WHEN** a valid stage 2 apply is made
- **THEN** `GITHUB_STEP_SUMMARY` gains, before the section `## Stage 2-github: applied`, a section that starts with the line `## Stage 2-github: write access` and holds the lines `Write access: labels` and `Read access only: planning, repos`

#### Scenario: The write access section stays when the apply fails
- **WHEN** a valid stage 2 apply is made but OpenTofu's apply exits 1
- **THEN** `GITHUB_STEP_SUMMARY` holds the section `## Stage 2-github: write access` with the line `Write access: labels`

#### Scenario: No write access is said too
- **WHEN** a valid stage 2 apply is made in which both plans change only the output `units`
- **THEN** that section holds the lines `Write access: none` and `Read access only: labels, planning, repos`

### Requirement: Apply adopts only the sealed imports
Apply SHALL NOT be how an existing object gets into a stage's state unless that object was
sealed with its description (spec `stage-import`). When the approved plan imports any object, or
the new plan imports an object not sealed, the command SHALL stop before comparing the plans,
before any write access is obtained and before anything is applied, naming the stage and every
such object and saying that an import needs a description and a new Plan.

#### Scenario: The new plan adopts an object
- **WHEN** a valid apply is made but the new plan also imports `google_folder.audit` (`importing` with id `folders/456`), with no other change to it, and no import was sealed
- **THEN** it stops with a message that contains `nothing was applied to stage 2-project-factory`, `would adopt google_folder.audit` and `needs a description`
- **AND** nothing is applied and `GITHUB_STEP_SUMMARY` is unchanged

#### Scenario: The approved plan adopts an object
- **WHEN** a valid apply is made but both the approved plan and the new plan also import `google_folder.audit` with id `folders/456`
- **THEN** it stops with a message that contains `nothing was applied to stage 2-project-factory` and `would adopt google_folder.audit`
- **AND** nothing is applied

#### Scenario: Stage 2 gets no write access for a plan that adopts
- **WHEN** a valid stage 2 apply is made but the new plan also imports `module.repos.github_repository.repo["loom"]`, which was not sealed
- **THEN** it stops with a message that contains `nothing was applied to stage 2-github` and `would adopt module.repos.github_repository.repo["loom"]`
- **AND** no write token is made, nothing is applied, and each token the fake GitHub API made was revoked

### Requirement: Settings, the key ring among them, and the approved plan are checked before anything is called
Before calling any external command the command SHALL check `SEED_PROJECT`, `STATE_BUCKET`,
`KEYRING`, `PLANNED_GENERATION` and `GITHUB_STEP_SUMMARY`, the stage, and that the stage holds a
saved plan, and SHALL stop naming every problem it finds. It SHALL read no state key setting.
A valid apply has `KEYRING` and no `STATE_KEY_<N>_<NAME>` (design.md of `missing-app-blocks-only-its-modules`, Decision 1).

#### Scenario: Apply settings are missing
- **WHEN** a valid apply is made with both `KEYRING` and `PLANNED_GENERATION` unset
- **THEN** it stops with one message that names both settings
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: An apply setting is malformed
- **WHEN** a valid apply is made with `PLANNED_GENERATION=latest`, or with `KEYRING=example-ring`, or with `STATE_BUCKET=gs://example-state`
- **THEN** it stops with a message that names the malformed setting
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Main's state key settings have no effect on Apply
- **WHEN** a valid apply is made with `STATE_KEY_0_BOOTSTRAP`, `STATE_KEY_1_RESMAN` and `STATE_KEY_2_GITHUB` set to `projects/x/locations/y/keyRings/z/cryptoKeys/other`
- **THEN** the command exits 0 and the stage was applied, with the same external calls as without them
- **AND** no `gcloud` or `tofu` call sees any of them

#### Scenario: Unknown stage to apply
- **WHEN** the command is run as `stage apply 3-nothing` where `tofu/3-nothing/` does not exist, or as `stage apply resman`, with valid settings
- **THEN** it stops with a message `unknown stage <stage>` that names the stage
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: No approved plan in the stage
- **WHEN** a valid apply is made but `tofu/2-project-factory/plan.tfplan` does not exist
- **THEN** it stops with a message that contains `no approved plan for stage 2-project-factory` and `plan-id open`
- **AND** it calls neither `gcloud` nor `tofu`

### Requirement: Apply finds the stage's key on the key ring by its label
The command SHALL list the keys of `KEYRING` with the job's own sign-in, before it obtains the
stage's read-write access, and use the one key labelled `tackler-role=state-<stage>`; for stage
`0-org-setup` OpenTofu SHALL get `state_keys` and `app_keys` as `stage-plan` gives them. A
missing or doubled key, or a listing that fails, SHALL stop it before the read-write access.

#### Scenario: Apply finds the key by its label
- **WHEN** a valid apply is made in which the key labelled `tackler-role=state-2-project-factory` is named `t49-k3y1rs`
- **THEN** the stage was applied and every `tofu` call's encryption uses `projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/t49-k3y1rs`
- **AND** the key ring was listed without acting as any other account, before the read-write access of `tackler-project-factory-rw@example-seed.iam.gserviceaccount.com` was obtained

#### Scenario: Apply's key is missing or the ring can't be listed
- **WHEN** a valid apply is made but the key ring holds no key labelled `tackler-role=state-2-project-factory`, and again but listing the keys of the key ring fails
- **THEN** it stops with a message that contains `tackler-role=state-2-project-factory` (the first time) or `can't list the keys of projects/example-seed/locations/europe-north1/keyRings/example-ring` (the second)
- **AND** the read-write access is not obtained, the state is not read, nothing is applied and `GITHUB_STEP_SUMMARY` is unchanged

#### Scenario: Stage 0's Apply gets the names of its keys
- **WHEN** `stage apply 0-org-setup` is made as a valid apply but for stage `0-org-setup`, with `PLANNED_GENERATION=1700000000000001` and that state generation
- **THEN** the stage is applied, and every `tofu` call that plans gets `state_keys` = `{"0-org-setup" = "key-0", "1-resman" = "key-1", "2-project-factory" = "key-pf", "2-github" = "key-2", "3-weave" = "key-weave"}` and `app_keys` = `{"readonly" = "app-readonly", "repos" = "app-repos", "labels" = "app-labels", "planning" = "app-planning"}`

### Requirement: The Apply workflow takes its settings from the branch `environment`
`.github/workflows/apply.yaml` SHALL take its settings as `.github/workflows/plan.yaml` does (spec
`plan-run`): from `bootstrap.env` on the branch `environment` only.

#### Scenario: Apply's settings come from the branch `environment`
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** exactly one step of the job `apply` checks out `refs/heads/environment` into the directory `environment`, and the next one appends `environment/bootstrap.env` to `GITHUB_ENV` and does nothing else, both after the checkout of the code and before the sign-in
- **AND** the sign-in takes its provider from `env.WIF_PROVIDER` and its project from `env.SEED_PROJECT`, and no line of the file sets one of the names in `bootstrap.env`
- **AND** the file reads no repository variable (`vars.`)
- **AND** the step that runs `stage apply` gets nothing from `github.token`

### Requirement: Apply gives the stage the settings Plan gives it
Every `tofu` call of `stage apply` that plans SHALL get the settings the stage declares, as
`stage-plan` gives them ("A stage gets the settings it declares"), from the same settings. When
the setting of a declared input is missing or empty, the command SHALL stop before calling
anything, naming every such setting. A caller's own value for any of these inputs SHALL NOT reach
OpenTofu.

#### Scenario: Stage 0's Apply gets its settings
- **WHEN** `stage apply 0-org-setup` is made as a valid apply but for stage `0-org-setup`, with `PLANNED_GENERATION=1700000000000001` and that state generation, `tofu/0-org-setup/` declaring the nine inputs of `stage-plan`'s table other than `owner`, and the settings `SEED_PROJECT_NUMBER=123456789012`, `ORG_ID=111122223333`, `BILLING_ACCOUNT=0A0A0A-1B1B1B-2C2C2C`, `ALERT_EMAIL=alerts@example.com`, `GITHUB_REPOSITORY_ID=987654321`, `GITHUB_REPOSITORY_OWNER_ID=12345678` and `TF_VAR_org_id=999`
- **THEN** the stage is applied, and every `tofu` call that plans gets `seed_project` = `example-seed`, `seed_project_number` = `123456789012`, `state_bucket` = `example-state`, `kms_key_ring` = `projects/example-seed/locations/europe-north1/keyRings/example-ring`, `org_id` = `111122223333`, `billing_account` = `0A0A0A-1B1B1B-2C2C2C`, `alert_email` = `alerts@example.com`, `repo_id` = `987654321` and `owner_id` = `12345678`
- **AND** `999` reaches no `tofu` call

#### Scenario: Apply's declared setting is missing
- **WHEN** a valid apply is made in which `tofu/2-project-factory/` declares `billing_account` and `BILLING_ACCOUNT` is unset
- **THEN** it stops with a message that names `BILLING_ACCOUNT`
- **AND** it calls neither `gcloud` nor `tofu`, nothing is applied and `GITHUB_STEP_SUMMARY` is unchanged

#### Scenario: Apply passes only the declared settings
- **WHEN** a valid apply is made in which `tofu/2-project-factory/` declares no input of `stage-plan`'s table, with `ORG_ID=111122223333` set
- **THEN** the stage is applied and no `tofu` call gets any input of the table

### Requirement: Apply installs Tackler's provider from the checked-out code
The Apply workflow's job `apply` SHALL build Tackler's GitHub provider from the checked-out code
before the Google sign-in, as the Plan workflow does, and OpenTofu SHALL install it from that
build only.

#### Scenario: Apply installs Tackler's provider from the checked-out code
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** exactly one step of the job `apply` builds Tackler's GitHub provider from the checked-out code, as the Plan workflow's step does, after that job's step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step downloads Tackler's provider

### Requirement: Apply leaves out exactly the modules the approved plan left out
`stage apply 2-github` SHALL leave out of its new plan and its apply exactly the modules the
sealed plan records as left out, whatever their Apps' state now, and SHALL obtain no credential
for them. Every other module with a GitHub credential SHALL get its credential as before, and
one that can't SHALL stop Apply with the upstream reason.

#### Scenario: A module left out at Plan is left out at Apply
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning`
- **THEN** the stage is applied, the new plan and the apply both leave out module `planning` (design.md of `missing-app-blocks-only-its-modules`, Decision 1), and modules `repos` and `labels` are planned and applied
- **AND** no token of `t49-tackler-tracking` and no read token for `planning` is made, and OpenTofu gets `none` as the `planning` module's token

#### Scenario: A module whose App became ready since Plan stays left out
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning`, every App now being ready and installed
- **THEN** module `planning` is still left out, and no token for it is made

#### Scenario: A module that was planned still needs its credential
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning`, but the fake GitHub API refuses the read token for `repos` with status 422 and the body `example-refusal`
- **THEN** it stops with a message that contains `can't get read access for module repos` and `example-refusal`
- **AND** the new plan is not made and nothing is applied

#### Scenario: A sealed plan that left nothing out
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out no module
- **THEN** the new plan and the apply leave out no module, as in "Stage 2 is applied"

### Requirement: Apply's run page names the modules left out and why
When the sealed plan left out modules, `stage apply 2-github` SHALL say on its run page, before
OpenTofu applies, which modules were left out and the reason the Plan run gave for each, and the
write access section SHALL name them in neither of its lines.

#### Scenario: The run page names the modules left out
- **WHEN** a valid stage 2 apply is made of a sealed plan that left out module `planning` because `config/github/apps/planning.client-id` was missing
- **THEN** `GITHUB_STEP_SUMMARY` gains, before the section `## Stage 2-github: applied`, a section that starts with `## Stage 2-github: modules left out` and holds a line that starts with `` - `planning` `` and contains `config/github/apps/planning.client-id` and the sealed reason's link to the sign-in page, `https://tackler-737222645890.europe-north1.run.app/setup?app=t49-tackler-tracking`
- **AND** the section `## Stage 2-github: write access` holds the lines `Write access: labels` and `Read access only: repos`

#### Scenario: No section when nothing was left out
- **WHEN** a valid stage 2 apply is made
- **THEN** `GITHUB_STEP_SUMMARY` holds no line that starts with `## Stage 2-github: modules left out`

### Requirement: Apply builds the sign-in image from the checked-out code
The Apply workflow's job `apply` SHALL build the sign-in image (spec `signin-image`) from the
checked-out code before the Google sign-in, as the Plan workflow does, so that `stage apply` gets
its digest and layout from that build only.

#### Scenario: Apply builds the image before signing in
- **WHEN** `.github/workflows/apply.yaml` is read as text
- **THEN** exactly one step of the job `apply` builds the sign-in image from the checked-out code, as the Plan workflow's step does, after that job's step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step sets `SIGNIN_IMAGE` or `SIGNIN_IMAGE_LAYOUT` from anything but that build, and no step pushes an image or uses a container tool

### Requirement: Apply pushes the image the agreed plan deploys, before applying
When the plans agree and the new plan creates or updates a Cloud Run service, `stage apply` SHALL,
before OpenTofu applies, push the built image to the seed project's repository the plan names,
with the stage's read-write access only. It SHALL stop, applying and pushing nothing, when the
plan deploys any other image, deploys an image that is known only after apply, or creates or
updates a Cloud Run resource of a type other than `google_cloud_run_v2_service`.

#### Scenario: The image is pushed before the stage is applied
- **WHEN** a valid stage 2 apply is made in which both plans create the sign-in service with image `<registry>/example-seed/tackler/signin@<digest>`, `<registry>` being a stand-in Artifact Registry and `<digest>` the digest `SIGNIN_IMAGE` gives, and `SIGNIN_IMAGE_LAYOUT` names the built image's layout
- **THEN** the stage is applied, and before OpenTofu applies, the stand-in registry holds, in repository `example-seed/tackler/signin`, the manifest `<digest>` and every blob it refers to, byte-identical to the layout's
- **AND** every request to the stand-in registry carries the read-write access `ya29.token-rw` as its credential, and none names a tag

#### Scenario: What the repository holds is not uploaded again
- **WHEN** the image is pushed as in "The image is pushed before the stage is applied", but the stand-in registry already holds the base image's layers
- **THEN** no layer the registry already holds is uploaded, and the stage is applied

#### Scenario: Plans that differ push nothing
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but the new plan proposes a change the approved plan doesn't
- **THEN** it is refused for a difference, as for stage `2-github`, and no request writes to the stand-in registry

#### Scenario: The plan deploys another image
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but both plans name an image of another digest, and again an image in a repository outside `example-seed`, an image whose path holds a `..` segment, and one whose path holds an empty segment
- **THEN** it stops with a message that contains `nothing was applied to stage 2-github` and names the image the plan deploys and the digest `SIGNIN_IMAGE` gives (the first time) or the image (the others)
- **AND** no request writes to any registry, and the stage is not applied

#### Scenario: The plan makes another Cloud Run resource
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but both plans also create a `google_cloud_run_v2_job`, and again a `google_cloud_run_service`, and again a `google_cloud_run_v2_worker_pool`
- **THEN** it stops with a message that contains `nothing was applied to stage 2-github` and names the resource's address
- **AND** no request writes to any registry, and the stage is not applied

#### Scenario: The plan's image is known only after apply
- **WHEN** a valid stage 2 apply is made as in "The image is pushed before the stage is applied", but in both plans the service's image is known only after apply
- **THEN** it stops with a message that contains `nothing was applied to stage 2-github`, names the service's address and says its image is not known
- **AND** no request writes to any registry, and the stage is not applied

#### Scenario: The push fails
- **WHEN** the image is pushed as in "The image is pushed before the stage is applied", but the stand-in registry refuses an upload with an error and a message of its own
- **THEN** it stops with a message that contains `nothing was applied to stage 2-github` and the registry's message, and the stage is not applied
- **AND** `ya29.token-rw` appears nowhere in stdout, stderr or `GITHUB_STEP_SUMMARY`

#### Scenario: A plan that deploys no image pushes nothing
- **WHEN** a valid stage 2 apply is made (both plans change a label only), and again a valid apply of stage `2-project-factory`
- **THEN** the stage is applied, and no request is made to any registry

### Requirement: Apply gives stage 2 the sign-in image's digest as Plan does
Every `tofu` call of `stage apply` that plans SHALL get `signin_image` from `SIGNIN_IMAGE` as
`stage-plan` gives it ("Stage 2 gets the sign-in image's digest as a setting"); a missing value
SHALL stop it before anything is called.

#### Scenario: Stage 2's Apply gets the image's digest
- **WHEN** a valid stage 2 apply is made with `tofu/2-github/` declaring `signin_image`, `SIGNIN_IMAGE=sha256:` followed by 64 `a` and `TF_VAR_signin_image=sha256:` followed by 64 `b`
- **THEN** every `tofu` call that plans gets `signin_image` = `sha256:` followed by 64 `a`, and 64 `b` reaches no `tofu` call

#### Scenario: Stage 2's Apply stops without the image's digest
- **WHEN** a valid stage 2 apply is made with `tofu/2-github/` declaring `signin_image` and `SIGNIN_IMAGE` unset
- **THEN** it stops with a message that names `SIGNIN_IMAGE`, and calls neither `gcloud` nor `tofu`

### Requirement: An update that only fills in computed values is no change
When the plans are compared, an update that changes nothing but values known only after apply
(values the provider fills in, which the state lacks because the object was never read back)
SHALL count as no change.

#### Scenario: An update that only fills in values known after apply agrees with no change
- **WHEN** a valid apply is made, and the approved plan's only change is an update of `google_folder.units` whose changed attributes (`create_time`, `state`) are all known only after apply, and the new plan, having read the live folder, proposes no change at all
- **THEN** the stage is applied, from the new plan

#### Scenario: An update that fills in values and changes one the code sets still counts
- **WHEN** a valid apply is made, and the approved plan updates `google_folder.units`'s `display_name` and fills in its `create_time`, known only after apply, and the new plan proposes no change at all
- **THEN** it is refused for a difference

### Requirement: Stage 0's Apply starts a later stage's missing state
After stage `0-org-setup` is applied, Apply SHALL start the empty state of each later stage
whose directory exists and that has no state: as that stage's read-write account, encrypted
with that stage's key (found on the key ring by its label), holding no resource. A state that
exists SHALL be left alone. The run page SHALL name each state started. Apply of any other stage SHALL start no
state.

#### Scenario: A later stage's missing state is started
- **WHEN** `stage apply 0-org-setup` applies stage 0 and stage `2-github` has no state
- **THEN** the command exits 0, and OpenTofu, as `tackler-github-rw@example-seed.iam.gserviceaccount.com` with `key-2`, starts a state at the prefix `2-github` of `example-state` from a configuration with no resource
- **AND** the run page says the empty state of stage `2-github` was started

#### Scenario: An existing state is left alone
- **WHEN** `stage apply 0-org-setup` applies stage 0 and every later stage has its state
- **THEN** the command exits 0, no state is started, and OpenTofu runs nowhere but in `tofu/0-org-setup/`

#### Scenario: Only stage 0's Apply starts a state
- **WHEN** a valid apply is made and stage `2-github` has no state
- **THEN** the command exits 0, and no state is started

### Requirement: A failed start is tried again, then stops the run
An attempt to start a state that fails SHALL be tried again after a wait, a few times; a start
that still fails SHALL stop the run with the upstream message, saying that stage 0 was applied.

#### Scenario: A failed start is tried again
- **WHEN** `stage apply 0-org-setup` applies stage 0, stage `2-github` has no state, and its first attempt fails because `tackler-github-rw` can't be acted as yet
- **THEN** the command exits 0 and the state of `2-github` is started by a later attempt

#### Scenario: A start that keeps failing stops the run
- **WHEN** `stage apply 0-org-setup` applies stage 0, stage `2-github` has no state, and every attempt to start it fails with `Error: Failed to get existing workspaces: googleapi: Error 403: denied`
- **THEN** the command exits 1, with a message that says stage 0 was applied, names stage `2-github` and contains `Error 403: denied`

### Requirement: A later stage's state is looked for and started at its own place
Stage 0's Apply SHALL look for a later stage's state, and start a missing one, at the place the
stage names (spec `state-move`), as that stage's read-write account, not with stage 0's access.
A state still at the place the stage moves from SHALL count as its state.

#### Scenario: A later stage's missing state is started at its own place
- **WHEN** `stage apply 0-org-setup` applies stage 0, stage `2-project-factory`'s `state-place.json` names the bucket labelled `iac-stage-state`, prefix `2-project-factory` and accounts `iac-pf`, with no `from`, and it has no state there
- **THEN** the command exits 0, whether the state exists is read as `iac-pf-rw@example-seed.iam.gserviceaccount.com`, and OpenTofu, as that account, starts a state at the prefix `2-project-factory` of that bucket

#### Scenario: A state still at the place it moves from is left alone
- **WHEN** `stage apply 0-org-setup` applies stage 0, and stage `2-project-factory` has no state at the place its `state-place.json` names but has one at its `from` place
- **THEN** the command exits 0 and no state is started

#### Scenario: Stage 0 at its own place finds the later stages' states
- **WHEN** `stage apply 0-org-setup` applies stage 0 whose `state-place.json` names the bucket labelled `iac-org-state` and accounts `iac-org`, and every later stage has its state
- **THEN** the command exits 0, no later stage's state is read as `iac-org-rw`, and no state is started

### Requirement: Apply gives outputs_bucket as Plan does
Every `tofu` call of `stage apply` that plans SHALL get the input `outputs_bucket`, when the
stage declares it, as `stage-plan` gives it ("A stage that declares outputs_bucket gets
iac-outputs' name"). A caller's own value SHALL NOT reach OpenTofu.

#### Scenario: The project factory's Apply gets iac-outputs' name
- **WHEN** a valid apply is made in which `tofu/2-project-factory/` declares `outputs_bucket`, the seed project's bucket labelled `tackler-role=iac-outputs` is `t49-outabc`, and `TF_VAR_outputs_bucket=other` is in its environment
- **THEN** the stage is applied, every `tofu` call that plans gets `outputs_bucket` = `t49-outabc`
- **AND** `other` reaches no `tofu` call

### Requirement: Apply gives Tackler's Temporal key to the stage that asks for it
When the stage's code declares the input `token_temporal`, Apply SHALL read the newest version of the
secret `temporal-admin-key` in the seed project with the job's own sign-in, mask it, and give it to
OpenTofu as that input where OpenTofu reads or changes live objects. For any other stage it SHALL read
no such secret. A key that can't be read SHALL stop it, with the upstream reason, before a new plan.

In the scenarios the secret holds `example-temporal-key` and a newline.

#### Scenario: The stage gets the Temporal key
- **WHEN** a valid apply is made and `tofu/2-project-factory/` declares `token_temporal`
- **THEN** the stage is applied, and OpenTofu gets `example-temporal-key` as `token_temporal` when it makes the new plan and when it applies it
- **AND** stdout holds the line `::add-mask::example-temporal-key`, and the key is nowhere else in stdout or stderr, nowhere in `GITHUB_STEP_SUMMARY`, and in no argument of any call

#### Scenario: A stage that doesn't ask gets no Temporal key
- **WHEN** a valid apply is made and `tofu/2-project-factory/` doesn't declare `token_temporal`
- **THEN** the stage is applied, no secret is read, and OpenTofu gets `none` as `token_temporal`

#### Scenario: The Temporal key can't be read
- **WHEN** a valid apply is made, `tofu/2-project-factory/` declares `token_temporal`, and the secret has no version, and again with a version that is empty
- **THEN** it stops with a message that contains `temporal-admin-key`, and the first time also Google Cloud's own message
- **AND** OpenTofu makes no new plan

### Requirement: Apply gives Tackler's Grafana key to the stage that asks for it
When the stage's code declares the input `token_grafana`, Apply SHALL read the newest version of the secret `grafana-admin-key` in the seed
project with the job's own sign-in, mask it, and give it to OpenTofu as that input where OpenTofu reads or changes live objects. For any other
stage it SHALL read no such secret. A key that can't be read SHALL stop it, with the upstream reason, before a new plan.

In the scenarios the secret holds `example-grafana-key` and a newline.

#### Scenario: The stage gets the Grafana key
- **WHEN** a valid apply is made and `tofu/2-project-factory/` declares `token_grafana`
- **THEN** the stage is applied, and OpenTofu gets `example-grafana-key` as `token_grafana` when it makes the new plan and when it applies it
- **AND** stdout holds the line `::add-mask::example-grafana-key`, and the key is nowhere else in stdout or stderr, nowhere in `GITHUB_STEP_SUMMARY`, and in no argument of any call

#### Scenario: A stage that asks for both of Tackler's own keys
- **WHEN** a valid apply is made and `tofu/2-project-factory/` declares `token_temporal` and `token_grafana`
- **THEN** the stage is applied, and OpenTofu gets each key as its own input

#### Scenario: A stage that doesn't ask gets no Grafana key
- **WHEN** a valid apply is made and `tofu/2-project-factory/` doesn't declare `token_grafana`
- **THEN** the stage is applied, `grafana-admin-key` is not read, and OpenTofu gets `none` as `token_grafana`

#### Scenario: The Grafana key can't be read
- **WHEN** a valid apply is made, `tofu/2-project-factory/` declares `token_grafana`, and the secret has no version, and again with a version that is empty
- **THEN** it stops with a message that contains `grafana-admin-key`, and the first time also Google Cloud's own message
- **AND** OpenTofu makes no new plan

### Requirement: Apply gives Grafana's key for Claude to the stage that asks for it
When the stage's code declares the input `token_claude`, Apply SHALL read the newest version of the secret `claude-thread-key` in the seed
project with the job's own sign-in, mask it, and give it to OpenTofu as that input where OpenTofu reads or changes live objects. For any other
stage it SHALL read no such secret. A key that can't be read SHALL stop it, with the upstream reason, before a new plan.

In the scenarios the secret holds `example-claude-key` and a newline.

#### Scenario: The stage gets the key for Claude
- **WHEN** a valid apply is made and `tofu/2-project-factory/` declares `token_claude`
- **THEN** the stage is applied, and OpenTofu gets `example-claude-key` as `token_claude` when it makes the new plan and when it applies it
- **AND** stdout holds the line `::add-mask::example-claude-key`, and the key is nowhere else in stdout or stderr, nowhere in `GITHUB_STEP_SUMMARY`, and in no argument of any call

#### Scenario: The key for Claude is missing
- **WHEN** a valid apply is made, `tofu/2-project-factory/` declares `token_claude`, the key is described for that stage, and the secret has no version
- **THEN** it stops with a message that contains `claude-thread-key` and Google Cloud's own message, and OpenTofu makes no new plan
- **AND** the run page shows the steps to make the key
