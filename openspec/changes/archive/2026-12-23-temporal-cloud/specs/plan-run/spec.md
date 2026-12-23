## MODIFIED Requirements

### Requirement: Stages are planned in order and the run stops at the first with changes
The run SHALL plan the stages in the order `0-org-setup`, `2-project-factory`, `2-github`,
`3-weave`, each as `stage plan <stage>` plans it but the stage named to untaint in, which is planned against an
untainted copy of its state (spec `stage-untaint`), and SHALL use no stage after the first stage
whose plan has changes, or after the stage named to untaint in. It SHALL NOT use stage
`1-resman`, which folded into stage 0, even where its directory exists or its key is on the key
ring.

#### Scenario: Planning stops at the first stage with changes
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** stage `0-org-setup` is planned, then stage `2-project-factory`
- **AND** stages `2-github` and `3-weave` are not used

#### Scenario: All stages are planned when none has changes
- **WHEN** a valid run is made and no stage has changes
- **THEN** stages `0-org-setup`, `2-project-factory`, `2-github` and `3-weave` are planned, in that order

#### Scenario: Stage 1 is not planned
- **WHEN** a valid run is made in a directory that also holds `tofu/1-resman/`, with the key `key-1` labelled `tackler-role=state-1-resman` on the key ring, and no stage has changes
- **THEN** stage `1-resman` is not used
- **AND** stage `0-org-setup` is still given `key-1` as stage `1-resman`'s key name in `state_keys`

#### Scenario: Each stage is planned with its own key
- **WHEN** a valid run is made and no stage has changes
- **THEN** each stage `<n>-<name>`'s state and plan are encrypted with its own key, the one labelled `tackler-role=state-<n>-<name>` on the key ring, as `stage-plan` encrypts them, and with no other stage's key
- **AND** only stage `0-org-setup` is given the inputs `state_keys` and `app_keys`, as `stage-plan` gives them

#### Scenario: The stopping stage keeps its saved plan and no other does
- **WHEN** a valid run is made, stage `2-project-factory` has changes, and `tofu/0-org-setup/plan.tfplan` and `tofu/2-github/plan.tfplan` exist before the run
- **THEN** afterwards `tofu/2-project-factory/plan.tfplan` exists and neither `tofu/0-org-setup/plan.tfplan` nor `tofu/2-github/plan.tfplan` does

#### Scenario: Stage 2 is planned from its state alone
- **WHEN** a valid run is made, stage `2-github` has changes, and a GitHub App token (`ghs_example`) and a GitHub token (`ghs_ambient`) are in the run's environment
- **THEN** stage `2-github` is planned with the placeholder `none` as every module's GitHub token
- **AND** none of `ghs_example` and `ghs_ambient` reaches OpenTofu

### Requirement: The run page says what was planned and what comes next
The run SHALL append to `GITHUB_STEP_SUMMARY` the section `stage plan` writes for each planned
stage (for the stage named to untaint in, with the objects to untaint, as spec `stage-untaint`
says), in order, then one section on the stage to apply: the stages not planned and that the next
run plans them, the modules needing write access when it is `2-github`, or nothing to apply.

#### Scenario: The run page of a run that stops at the project factory stage
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** `GITHUB_STEP_SUMMARY` holds a `## Stage 0-org-setup` section, then a `## Stage 2-project-factory` section, then a section that starts with `## Stage to apply: 2-project-factory` and holds the line `Not planned: 2-github, 3-weave. The next Plan run plans them, after 2-project-factory is applied.`
- **AND** it holds no `## Stage 2-github` section and no line starting with `Modules that need write access at Apply`

#### Scenario: The run page of a run that stops at stage 0
- **WHEN** a valid run is made and stage `0-org-setup` has changes
- **THEN** the last section starts with `## Stage to apply: 0-org-setup` and holds the line `Not planned: 2-project-factory, 2-github, 3-weave. The next Plan run plans them, after 0-org-setup is applied.`

#### Scenario: The run page when stage 2 is to apply
- **WHEN** a valid run is made and stage `2-github` has changes in modules `repos` and `labels`
- **THEN** the last section starts with `## Stage to apply: 2-github` and holds the line `Modules that need write access at Apply: labels, repos`
- **AND** it holds the line `Not planned: 3-weave. The next Plan run plans them, after 2-github is applied.`

#### Scenario: The run page when the last stage is to apply
- **WHEN** a valid run is made and stage `3-weave` has changes
- **THEN** the last section starts with `## Stage to apply: 3-weave`, and holds no line starting with `Not planned` or `Modules that need write access`

#### Scenario: The run page when stage 2 is to apply with changes outside any module
- **WHEN** a valid run is made and stage `2-github` has changes only outside any module
- **THEN** the last section holds the line `Modules that need write access at Apply: none`

#### Scenario: The run page when nothing changed
- **WHEN** a valid run is made and no stage has changes
- **THEN** `GITHUB_STEP_SUMMARY` holds the sections `## Stage 0-org-setup`, `## Stage 2-project-factory`, `## Stage 2-github` and `## Stage 3-weave`, in order, then a section that starts with `## Nothing to apply` and holds the line `No stage has changes.`

#### Scenario: No "root" on the run page
- **WHEN** any of the runs in this spec is made, with fakes whose own output does not contain `root`
- **THEN** none of stdout, stderr, `GITHUB_OUTPUT` and `GITHUB_STEP_SUMMARY` contains `root` (any case), `Roots to plan` or `Changes made outside Tackler`
