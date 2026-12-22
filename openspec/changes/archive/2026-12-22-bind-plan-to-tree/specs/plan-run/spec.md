## MODIFIED Requirements

### Requirement: A run with a stage to apply seals it for Apply
When the run reports a stage to apply, it SHALL write to `sealed-plan/` exactly that stage's
saved plan, dependency lock and provider directory, under `sealed-plan/<stage>/`, for stage
`2-github` also the record of the modules it left out and why, and the record
`plan-meta.json` of the run, and nothing else. In these scenarios `tofu init` in each stage
leaves a dependency lock and a provider binary whose contents name the stage.

#### Scenario: The stage to apply is sealed
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** `sealed-plan/` holds exactly `plan-meta.json`, `2-project-factory/plan.tfplan`, `2-project-factory/.terraform.lock.hcl` and the files under `2-project-factory/.terraform/`, each with the same content as the file of that name in `tofu/2-project-factory/`
- **AND** nothing of stage `0-org-setup` is in `sealed-plan/`

#### Scenario: The record tells Apply what was planned
- **WHEN** a valid run is made and stage `2-github` has changes in modules `labels` and `repos`, and `plan-id open` (spec `plan-id`) is given its plan ID and a copy of its `sealed-plan/`, in a checkout with the tree `bbbbccccddddeeeeffff00001111222233334444`
- **THEN** `plan-id open` reports `stage=2-github`, `state-generation=1700000000000003` and `modules=labels,repos`

#### Scenario: A stale sealed plan is replaced
- **WHEN** a valid run is made, stage `0-org-setup` has changes, and `sealed-plan/2-project-factory/plan.tfplan` and `sealed-plan/stale.txt` exist before the run
- **THEN** afterwards `sealed-plan/` holds only `plan-meta.json` and files under `sealed-plan/0-org-setup/`

#### Scenario: The modules left out are sealed for Apply
- **WHEN** a valid run is made in which stage `2-github` has changes in module `labels` and `config/github/apps/planning.client-id` is missing, `plan-id open` is given its plan ID and a copy of its `sealed-plan/` in a checkout with the tree `bbbbccccddddeeeeffff00001111222233334444`, and `stage apply 2-github` (spec `stage-apply`) is then made in that directory
- **THEN** `stage apply` leaves out module `planning` and no other, and its run page gives the reason the Plan run's page gave

### Requirement: The run page shows the plan ID and how to apply it
When the run seals a stage, its "Stage to apply" section SHALL show the plan ID, the run's number,
a colon and 16 lower-case hexadecimal digits, alone in its own fenced code block so that it can be
copied in one tap; right after that block it SHALL say how to apply it, with a link to Setup ·
Apply's workflow page, and say that it holds only while main has the planned files, whichever commit holds them.

#### Scenario: The plan ID on the run page
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** the section that starts with `## Stage to apply: 2-project-factory` holds the line `Plan ID:`, an empty line, then exactly three lines: ```` ``` ````, a line that matches `^555:[0-9a-f]{16}$`, and ```` ``` ````
- **AND** after an empty line, the next line is `To apply it, [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.`
- **AND** it holds the line `The plan ID holds only while main has the files planned here (git tree bbbbccccdddd), and for one day. After that, run Setup · Plan again.`

#### Scenario: The plan ID is shown once
- **WHEN** a valid run is made and stage `2-github` has changes
- **THEN** exactly one line of `GITHUB_STEP_SUMMARY` starts with `Plan ID:`, in the last section, the plan ID appears exactly once in `GITHUB_STEP_SUMMARY`, and it appears nowhere in `GITHUB_OUTPUT`

### Requirement: The plan ID changes with anything sealed
The plan ID SHALL depend only on what is sealed, so two runs that seal the same files and record
show the same plan ID, and changing, adding or removing any of it gives a different one.

#### Scenario: The same seal gives the same plan ID
- **WHEN** two valid runs are made in which stage `2-project-factory` has changes, with the same answers from the fakes
- **THEN** both run pages show the same plan ID

#### Scenario: The same files at another commit give the same plan ID
- **WHEN** two valid runs are made in which stage `2-project-factory` has changes, with the same answers from the fakes, one with `GITHUB_SHA=aaaabbbbccccddddeeeeffff0000111122223333` and one with `GITHUB_SHA=1111222233334444555566667777888899990000`
- **THEN** both run pages show the same plan ID

#### Scenario: A different seal gives a different plan ID
- **WHEN** a valid run in which stage `2-project-factory` has changes is made again with exactly one of these different: the saved plan's content, the dependency lock's content, the provider binary's content, an extra file under `.terraform/` left by `tofu init`, the state generation (`1700000000000009`), the modules (`repos` only), the run's number (`556`), or the checkout's tree (`2222333344445555666677778888999900001111`)
- **THEN** its run page shows a different plan ID from the first run's, and for the run's number `556` the plan ID starts with `556-`

#### Scenario: Different modules left out give a different plan ID
- **WHEN** a valid run in which stage `2-github` has changes in module `labels` and `config/github/apps/planning.client-id` is missing is made again with the same answers from the fakes but `config/github/apps/repos.client-id` missing too
- **THEN** its run page shows a different plan ID from the first run's

## REMOVED Requirements

### Requirement: The run's settings are checked before anything is called
**Reason**: the run no longer uses its commit, and reads its checkout's git tree instead.
**Migration**: replaced by "The run's settings and files are checked before any stage is used".

## ADDED Requirements

### Requirement: The run's settings and files are checked before any stage is used
Before using any stage the run SHALL check `SEED_PROJECT`, `STATE_BUCKET`, `KEYRING`,
`GITHUB_OUTPUT`, `GITHUB_STEP_SUMMARY`, and the run's number `GITHUB_RUN_ID`, and SHALL stop naming every one that is missing or malformed. A valid run has
`GITHUB_RUN_ID=555` and `KEYRING`, and no `STATE_KEY_<N>_<NAME>` setting (design.md, Decision 1),
and its checkout has the git tree `bbbbccccddddeeeeffff00001111222233334444`. The run SHALL
read that tree before using any stage, and SHALL stop when it can't.

#### Scenario: Run settings are missing
- **WHEN** a valid run is made with both `SEED_PROJECT` and `GITHUB_OUTPUT` unset
- **THEN** it stops with one message that names both settings
- **AND** it uses no stage

#### Scenario: A run setting is malformed
- **WHEN** a valid run is made with `STATE_BUCKET=gs://example-state`, and again with `KEYRING=example-ring`
- **THEN** it stops with a message that names `STATE_BUCKET` (the first time) or `KEYRING` (the second)
- **AND** it uses no stage

#### Scenario: The key ring is missing
- **WHEN** a valid run is made with `KEYRING` unset
- **THEN** it stops with a message that names `KEYRING`
- **AND** it uses no stage and calls neither `gcloud` nor `tofu`

#### Scenario: The run's number is missing or malformed
- **WHEN** a valid run is made with `GITHUB_RUN_ID` unset, and again with `GITHUB_RUN_ID=12a`
- **THEN** each time it stops with a message that names `GITHUB_RUN_ID`
- **AND** it uses no stage, even when no stage would have changes

#### Scenario: The checkout's tree can't be read
- **WHEN** a valid run is made but `git` fails with `fatal: not a git repository`
- **THEN** it stops with a message that contains `fatal: not a git repository`
- **AND** it uses no stage
