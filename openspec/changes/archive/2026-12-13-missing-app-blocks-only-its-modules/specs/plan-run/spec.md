## ADDED Requirements

### Requirement: The run page's last section names the modules left out
When the run plans stage `2-workloads` and that stage leaves out a module (spec `stage-plan`), the
run page SHALL keep stage 2's section on the modules left out, and its last section SHALL name
them, whether or not there is a stage to apply. In these scenarios `config/github/apps/` holds
main's manifests and client IDs and each App key has an enabled version, unless they say otherwise.

#### Scenario: Modules left out when stage 2 is to apply
- **WHEN** a valid run is made in which stage `2-workloads` has changes in module `labels` and `config/github/apps/planning.client-id` is missing
- **THEN** `GITHUB_STEP_SUMMARY` holds, after the section `## Stage 2-workloads`, the section `## Stage 2-workloads: modules left out`
- **AND** the last section starts with `## Stage to apply: 2-workloads` and holds the lines `Modules that need write access at Apply: labels` and `Left out until their Apps are ready: planning`

#### Scenario: Modules left out when nothing changed
- **WHEN** a valid run is made in which no stage has changes and `config/github/apps/planning.client-id` is missing
- **THEN** the last section starts with `## Nothing to apply` and holds the line `Left out until their Apps are ready: planning`

#### Scenario: No line when nothing is left out
- **WHEN** a valid run is made in which stage `2-workloads` has changes in module `labels`
- **THEN** no line of `GITHUB_STEP_SUMMARY` starts with `Left out until their Apps are ready`

### Requirement: Leaving out every credentialed module is a valid result
A run in which stage `2-workloads` leaves out every module with a GitHub credential SHALL be a run
like any other: it SHALL exit 0, report a stage to apply only if something outside those modules
changes, and say on its run page that they were left out.

#### Scenario: Every module left out and nothing else changes
- **WHEN** a valid run is made in which no stage has changes outside modules `repos`, `labels` and `planning`, the key labelled `tackler-role=app-readonly` has no enabled version, and `sealed-plan/plan-meta.json` exists before the run
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=` and `changes=false`, and `sealed-plan/` does not exist afterwards
- **AND** the last section starts with `## Nothing to apply` and holds the line `Left out until their Apps are ready: labels, planning, repos`

#### Scenario: Every module left out and a project changes
- **WHEN** a valid run is made as in "Every module left out and nothing else changes", but stage `2-workloads` plans to create `module.unit["weave"].module.project["example"].google_project.this`
- **THEN** the command exits 0, `GITHUB_OUTPUT` holds `stage=2-workloads`, `changes=true` and `modules=unit`, and the stage is sealed
- **AND** the last section holds the lines `Modules that need write access at Apply: unit` and `Left out until their Apps are ready: labels, planning, repos`

## MODIFIED Requirements

### Requirement: A run with a stage to apply seals it for Apply
When the run reports a stage to apply, it SHALL write to `sealed-plan/` exactly that stage's
saved plan, dependency lock and provider directory, under `sealed-plan/<stage>/`, for stage
`2-workloads` also the record of the modules it left out and why, and the record
`plan-meta.json` of the run, and nothing else. In these scenarios `tofu init` in each stage
leaves a dependency lock and a provider binary whose contents name the stage.

#### Scenario: The stage to apply is sealed
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** `sealed-plan/` holds exactly `plan-meta.json`, `1-resman/plan.tfplan`, `1-resman/.terraform.lock.hcl` and the files under `1-resman/.terraform/`, each with the same content as the file of that name in `tofu/1-resman/`
- **AND** nothing of stage `0-bootstrap` is in `sealed-plan/`

#### Scenario: The record tells Apply what was planned
- **WHEN** a valid run is made and stage `2-workloads` has changes in modules `labels` and `repos`, and `plan-id open` (spec `plan-id`) is given its plan ID and a copy of its `sealed-plan/`, at commit `aaaabbbbccccddddeeeeffff0000111122223333`
- **THEN** `plan-id open` reports `stage=2-workloads`, `state-generation=1700000000000003` and `modules=labels,repos`

#### Scenario: A stale sealed plan is replaced
- **WHEN** a valid run is made, stage `0-bootstrap` has changes, and `sealed-plan/1-resman/plan.tfplan` and `sealed-plan/stale.txt` exist before the run
- **THEN** afterwards `sealed-plan/` holds only `plan-meta.json` and files under `sealed-plan/0-bootstrap/`

#### Scenario: The modules left out are sealed for Apply
- **WHEN** a valid run is made in which stage `2-workloads` has changes in module `labels` and `config/github/apps/planning.client-id` is missing, `plan-id open` is given its plan ID and a copy of its `sealed-plan/` at commit `aaaabbbbccccddddeeeeffff0000111122223333`, and `stage apply 2-workloads` (spec `stage-apply`) is then made in that directory
- **THEN** `stage apply` leaves out module `planning` and no other, and its run page gives the reason the Plan run's page gave

### Requirement: The plan ID changes with anything sealed
The plan ID SHALL depend only on what is sealed, so two runs that seal the same files and record
show the same plan ID, and changing, adding or removing any of it gives a different one.

#### Scenario: The same seal gives the same plan ID
- **WHEN** two valid runs are made in which stage `1-resman` has changes, with the same answers from the fakes
- **THEN** both run pages show the same plan ID

#### Scenario: A different seal gives a different plan ID
- **WHEN** a valid run in which stage `1-resman` has changes is made again with exactly one of these different: the saved plan's content, the dependency lock's content, the provider binary's content, an extra file under `.terraform/` left by `tofu init`, the state generation (`1700000000000009`), the modules (`repos` only), the run's number (`556`), or the commit (`1111222233334444555566667777888899990000`)
- **THEN** its run page shows a different plan ID from the first run's, and for the run's number `556` the plan ID starts with `556-`

#### Scenario: Different modules left out give a different plan ID
- **WHEN** a valid run in which stage `2-workloads` has changes in module `labels` and `config/github/apps/planning.client-id` is missing is made again with the same answers from the fakes but `config/github/apps/repos.client-id` missing too
- **THEN** its run page shows a different plan ID from the first run's
