## MODIFIED Requirements

### Requirement: The Plan workflow only runs the command
`.github/workflows/plan.yaml` SHALL start by hand (optional inputs `stage` and `operations`,
passed through the environment) or on a push to `main`, with no `if:`, App or Gandi token or
secret. It SHALL sign in to Google once, as environment `plan`, run `stage plan-run` once in
concurrency group `tackler-state`, and keep what it sealed for one day.

#### Scenario: The workflow has no inputs and no conditions
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no line's key is `if:`, its `on:` holds `workflow_dispatch` and `push` with branches `[main]` and nothing else, and its `name:` is `"Setup · Plan"`
- **AND** `workflow_dispatch` has exactly the inputs `stage` and `operations`, each of type `string` and not required

#### Scenario: The maintenance inputs never reach a shell line
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** no step's `run:` contains `${{`, and the step that runs `stage plan-run` gets `OPERATIONS_STAGE` from `inputs.stage` and `OPERATIONS` from `inputs.operations` through `env:`

#### Scenario: The workflow holds no GitHub or Gandi credential
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** it contains neither `secrets.` nor `create-github-app-token` nor `gandi` (any case), and its only permissions are `contents: read` and `id-token: write`

#### Scenario: The workflow runs the command once
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step's `run:` contains `stage plan-run`, no step's `run:` contains `stage plan ` followed by a stage name, and the job has `environment: plan` and concurrency group `tackler-state`

#### Scenario: The workflow signs in once, as the plan environment
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `google-github-actions/auth`, pinned by commit hash, with `workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}` and no `service_account`, and it comes before the step that runs `stage plan-run`

#### Scenario: The workflow keeps the sealed plan for a day
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step uses `actions/upload-artifact`, pinned by commit hash, after the step that runs `stage plan-run`, with the artifact name, path, hidden-file, retention and no-files settings design.md (Decision 5) gives: name `plan`, path `sealed-plan/` only, retention one day, and no error or warning when there are no files
- **AND** that step has no `if:`, and no other step uploads anything

## ADDED Requirements

### Requirement: Maintenance operations are read and checked before anything is called
The run SHALL read operations from `OPERATIONS` and their stage from `OPERATIONS_STAGE` (both
empty: as before). Before any call it SHALL stop when only one is set, the stage is unknown, or
an operation (separated by line ends or `;`) is not `untaint <address>`, `import <address> <id>`,
`forget <address>` or `move <from> <to>` with literal addresses and a plain id (design.md); a
`forget` address has no instance key. An address SHALL appear in one operation at most.

#### Scenario: Operations without a stage
- **WHEN** a valid run is made with `OPERATIONS=untaint google_folder.units` and `OPERATIONS_STAGE` unset, and again with `OPERATIONS_STAGE=1-resman` and `OPERATIONS` empty, and again with `OPERATIONS_STAGE=3-other`
- **THEN** each time it stops with a message that names `OPERATIONS_STAGE` or `OPERATIONS`
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: A malformed operation
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman` and `OPERATIONS` one of `taint google_folder.units`, `untaint`, `untaint google_folder.units extra`, `import google_folder.units`, `forget google_folder.f[local.name]`, `move google_folder.a`, `untaint -lock=false`, `import google_folder.units -folders/1`, `import google_folder.units folders/"1"`, `forget google_folder.f["a"]` (OpenTofu's `removed` block takes no instance key)
- **THEN** each time it stops with a message that contains `operation` and quotes the malformed operation
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Operations one per line or separated by semicolons
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman` and `OPERATIONS` holding `untaint google_folder.units`, a blank line, and `forget google_folder.old; move google_folder.a google_folder.b` on the next line, and the stage's state and code allow all three
- **THEN** the run seals the three operations, in that order

#### Scenario: One address, one operation
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman` and `OPERATIONS=forget google_folder.units; import google_folder.units folders/1`, and again with `untaint google_folder.a; move google_folder.a google_folder.b`
- **THEN** each time it stops with a message that contains `google_folder.units` (`google_folder.a`) and `more than one operation`
- **AND** it calls neither `gcloud` nor `tofu`

### Requirement: Operations are sealed only for a stage the run reaches with nothing before it to apply
With operations, the run SHALL plan the stages before the operations' stage as it does without
them. When one of them has changes, the run SHALL stop, naming that stage and saying that the
operations were not sealed and that it is to be applied first. The stages after the operations'
stage SHALL NOT be used.

#### Scenario: An earlier stage has changes
- **WHEN** a valid run is made with `OPERATIONS_STAGE=2-workloads`, `OPERATIONS=untaint google_cloud_run_v2_service.tackler`, and stage `1-resman` has changes
- **THEN** it stops with a message that contains `stage 1-resman has changes`, `the operations for stage 2-workloads were not sealed` and `apply stage 1-resman first`
- **AND** stage `2-workloads` is not used and no `sealed-plan/` is left

#### Scenario: Later stages are not used
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman` and an operation the stage allows
- **THEN** stage `2-workloads` is not used

### Requirement: Each operation is checked against the stage's state and code before it is planned
The run SHALL first plan the operations' stage as without operations and tell from that plan
alone whether each operation can be done: `untaint` needs its address in the state and tainted;
`import` not in the state and in the code; `forget` in the state and no longer in the code;
`move` its first address as `forget` and its second as `import`. Otherwise it SHALL stop, naming
the operation and why, before the operations are planned.

#### Scenario: Untaint of an object not in the state or not tainted
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman`, `OPERATIONS=untaint google_folder.units`, and the stage's state holds no `google_folder.units`, and again holds it untainted
- **THEN** it stops with a message that contains `untaint google_folder.units` and `is not in the state of stage 1-resman`, and again `is not tainted`
- **AND** no `sealed-plan/` is left

#### Scenario: Import of an object in the state or not in the code
- **WHEN** a valid run is made with `OPERATIONS=import google_folder.units folders/1` for stage `1-resman`, and the state holds `google_folder.units`, and again the state doesn't hold it and the stage's plan would not create it
- **THEN** it stops with a message that contains `import google_folder.units` and `is already in the state of stage 1-resman`, and again `is not in the code of stage 1-resman`

#### Scenario: Forget of an object not in the state or still in the code
- **WHEN** a valid run is made with `OPERATIONS=forget google_folder.old` for stage `1-resman`, and the state holds no `google_folder.old`, and again holds it and the stage's plan would not destroy it
- **THEN** it stops with a message that contains `forget google_folder.old` and `is not in the state of stage 1-resman`, and again `is still in the code of stage 1-resman`

#### Scenario: Move between the wrong addresses
- **WHEN** a valid run is made with `OPERATIONS=move google_folder.a google_folder.b` for stage `1-resman`, where `google_folder.a` is not in the state; again where it is but is still in the code; again where `google_folder.b` is already in the state; and again where the stage's plan would not create `google_folder.b`
- **THEN** each time it stops with a message that contains `move google_folder.a google_folder.b` and the reason: `google_folder.a is not in the state`, `google_folder.a is still in the code`, `google_folder.b is already in the state`, `google_folder.b is not in the code`

### Requirement: The operations are planned on the runner only
The run SHALL plan the operations' stage with the operations: `import`, `forget` and `move` as
OpenTofu's `import`, `removed` (the object not destroyed) and `moved` blocks in a file that exists
only during the run, and `untaint` on a copy of the stage's state on the runner. It SHALL NOT
write the stage's state in the bucket, nor leave the copy or the file behind. OpenTofu reads the
object an import operation names to import it; no other live object is read.

#### Scenario: Untaint is planned on a copy of the state
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman`, `OPERATIONS=untaint google_folder.units` and the stage's state holds `google_folder.units` tainted
- **THEN** OpenTofu untaints `google_folder.units` only in a copy of the stage taken onto the runner, with no lock, before planning that copy with `-refresh=false`
- **AND** no `tofu` call in `tofu/1-resman/` is other than `init`, `plan` and `show`, and no directory or file the run made is left but `tofu/1-resman/plan.tfplan` and `sealed-plan/`

#### Scenario: The plan of the operations is the one sealed
- **WHEN** a valid run is made with operations for stage `1-resman`, the stage's plan without them saves `plan without operations` and the plan with them saves `plan with operations`
- **THEN** `sealed-plan/1-resman/plan.tfplan` holds `plan with operations`

#### Scenario: A plan that imports more than the import operations is not kept
- **WHEN** a valid run is made with `OPERATIONS=import google_folder.units folders/1` for stage `1-resman` and the plan with the operations also imports `google_folder.audit`
- **THEN** it stops with a message that contains `stage 1-resman would adopt google_folder.audit`

### Requirement: The operations are sealed with the plan
With operations, the run SHALL report their stage to apply and seal it, even when its plan has
no other changes, with the operations in the record, in their order, one canonical line each
(words separated by one space). Without operations the record SHALL be as before, so the same
seal gives the same plan ID.

#### Scenario: The record holds the operations
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman` and `OPERATIONS=untaint   google_folder.units`, and `plan-id open` (spec `plan-id`) is given its plan ID and a copy of its `sealed-plan/`, at the run's commit
- **THEN** `plan-id open` reports `stage=1-resman` and `operations=untaint google_folder.units`

#### Scenario: Operations are sealed without other changes
- **WHEN** a valid run is made with operations for stage `1-resman` that the stage allows, and the plan with them has no changes (`tofu plan` exits 0)
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=1-resman` and `changes=true`, and the run page shows a plan ID

#### Scenario: Other operations give another plan ID
- **WHEN** two valid runs with the same plan are made with operations `untaint google_folder.units` and `untaint google_folder.audit` for stage `1-resman`
- **THEN** their plan IDs differ

### Requirement: The run page lists the operations first
With operations, the run page SHALL start with a section `## Operations for stage <stage>` that
lists each operation in its canonical form, in a code block, before any stage's section.

#### Scenario: The operations on the run page
- **WHEN** a valid run is made with `OPERATIONS_STAGE=1-resman` and `OPERATIONS=untaint google_folder.units; forget google_folder.old`
- **THEN** the run page's first section is `## Operations for stage 1-resman`, holding the lines `untaint google_folder.units` and `forget google_folder.old` in a code block, followed by `## Stage 0-bootstrap` and `## Stage 1-resman`

### Requirement: Stage 2's tainted sign-in service is cleared through Plan and Apply
The production case SHALL work through the sealed operations: stage 2's Cloud Run service
`google_cloud_run_v2_service.tackler`, tainted in the state, is untainted by a Plan run with
`untaint google_cloud_run_v2_service.tackler` and the Apply of its plan ID.

#### Scenario: Plan seals the untaint and a plan without the replace
- **WHEN** a valid run is made with the repository's `tofu/2-workloads/`, `OPERATIONS_STAGE=2-workloads` and `OPERATIONS=untaint google_cloud_run_v2_service.tackler`, no earlier stage has changes, the stage's state holds that service tainted, the stage's plan without the operation replaces it, and the plan with the operation updates it in place
- **THEN** the run seals stage `2-workloads` with the operation, the sealed plan is the plan with the operation, and the run page lists the operation first and shows that plan's text
