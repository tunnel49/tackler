## MODIFIED Requirements

### Requirement: The Apply workflow only runs the commands
`.github/workflows/apply.yaml` SHALL start only by hand with a plan ID, with no `if:`, no secret
and no step that obtains a GitHub or Gandi credential: only `stage apply` obtains them. In
environment `apply` and concurrency group `tackler-state` it SHALL check the operator, check the
plan ID, fetch and open the sealed plan, and only then sign in to Google once and run
`stage apply` once, passing it the opened plan's stage, state generation and operations.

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
- **THEN** the step that runs `stage apply` takes the stage, `PLANNED_GENERATION` and `OPERATIONS` through `env:` from the outputs `stage`, `state-generation` and `operations` of the step that runs `plan-id open`
- **AND** it takes nothing from the output `modules`

#### Scenario: Plan and Apply never run at the same time
- **WHEN** `.github/workflows/apply.yaml` and `.github/workflows/plan.yaml` are read as text
- **THEN** both have concurrency group `tackler-state` with `cancel-in-progress: false`, and the Apply job has `environment: apply`

#### Scenario: Apply gets the same inputs as Plan
- **WHEN** `.github/workflows/apply.yaml` and `.github/workflows/plan.yaml` are read as text
- **THEN** the step that runs `stage apply` sets from repository variables (`vars.`) exactly the settings that the step that runs `stage plan-run` sets from them, each from the same variable, and `KEYRING` from `vars.GCP_KMS_KEYRING`
- **AND** it gets nothing from `github.token`

### Requirement: Apply adopts nothing
Apply SHALL adopt only the sealed import operations (spec `plan-run`). When either plan imports
an object no import operation in `OPERATIONS` names, it SHALL stop before comparing the plans,
obtaining write access or applying, naming the stage and those objects and saying that adopting
needs an approved run that reads the live objects: an import operation of Setup · Plan.

#### Scenario: The new plan adopts an object
- **WHEN** a valid apply is made but the new plan also imports `google_folder.audit` (`importing` with id `folders/456`), with no other change to it
- **THEN** it stops with a message that contains `nothing was applied to stage 1-resman`, `would adopt google_folder.audit` and `needs an approved run that reads the live objects`
- **AND** nothing is applied and `GITHUB_STEP_SUMMARY` is unchanged

#### Scenario: The approved plan adopts an object
- **WHEN** a valid apply is made but both the approved plan and the new plan also import `google_folder.audit` with id `folders/456`
- **THEN** it stops with a message that contains `nothing was applied to stage 1-resman` and `would adopt google_folder.audit`
- **AND** nothing is applied

#### Scenario: Stage 2 gets no write access for a plan that adopts
- **WHEN** a valid stage 2 apply is made but the new plan also imports `module.repos.github_repository.repo["loom"]`
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads` and `would adopt module.repos.github_repository.repo["loom"]`
- **AND** no write token is made, nothing is applied, and each token the fake GitHub API made was revoked

#### Scenario: A sealed import operation is applied
- **WHEN** a valid apply is made with `OPERATIONS=import google_folder.audit folders/456`, the live state holds no `google_folder.audit`, and both the approved plan and the new plan also import `google_folder.audit` with id `folders/456`
- **THEN** the stage is applied

## ADDED Requirements

### Requirement: Apply carries out the sealed operations
`stage apply` SHALL read the operations from `OPERATIONS` (none when empty), stop before any
call when they are malformed, and check each again against the live state as Plan did. Only then,
with every credential obtained, SHALL it untaint with the read-write access, plan again with the
run-only blocks Plan used, compare and apply as without operations, leaving no run-only file.
When the plans differ after an untaint, it SHALL say that the untaint was done and stays.

#### Scenario: Malformed operations stop Apply
- **WHEN** a valid apply is made with `OPERATIONS=untaint google_folder.f[local.name]`
- **THEN** it stops with a message that contains `operation`
- **AND** it calls neither `gcloud` nor `tofu`

#### Scenario: Operations are checked again against the live state
- **WHEN** a valid apply is made with `OPERATIONS=untaint google_folder.units` and the live state holds `google_folder.units` untainted, and again with `OPERATIONS=import google_folder.audit folders/456` and the live state holds `google_folder.audit`
- **THEN** it stops with a message that contains `untaint google_folder.units` and `is not tainted`, and again `import google_folder.audit` and `is already in the state of stage 1-resman`
- **AND** nothing is untainted or applied

#### Scenario: Untaint is done with the read-write access before the new plan
- **WHEN** a valid apply is made with `OPERATIONS=untaint google_folder.units` and the live state holds `google_folder.units` tainted
- **THEN** OpenTofu untaints `google_folder.units` in `tofu/1-resman/` once, with the read-write access, before the new plan, and the stage is applied
- **AND** without operations OpenTofu untaints nothing and the live state is not shown

#### Scenario: A failed untaint stops Apply with OpenTofu's message
- **WHEN** a valid apply is made with `OPERATIONS=untaint google_folder.units`, the live state holds it tainted, and `tofu untaint` fails with `Error: Failed to lock state`
- **THEN** it stops with a message that contains `tofu untaint failed for stage 1-resman` and `Failed to lock state`
- **AND** nothing is applied

#### Scenario: Plans that differ after an untaint
- **WHEN** a valid apply is made with `OPERATIONS=untaint google_folder.units`, the live state holds it tainted, and the new plan proposes another `display_name` than the approved plan
- **THEN** it is refused for a difference, with a message that also contains `the untaint of google_folder.units was done and stays` and `run Setup · Plan again`

#### Scenario: Stage 2's tainted sign-in service is untainted and applied
- **WHEN** a valid stage 2 apply is made with the repository's `tofu/2-workloads/`, `OPERATIONS=untaint google_cloud_run_v2_service.tackler`, the live state holds that service tainted, and both plans update it in place
- **THEN** OpenTofu untaints `google_cloud_run_v2_service.tackler` with the read-write access before the new plan, and the stage is applied
