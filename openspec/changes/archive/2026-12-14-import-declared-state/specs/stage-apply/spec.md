## RENAMED Requirements

- FROM: `### Requirement: Apply adopts nothing`
- TO: `### Requirement: Apply adopts only the sealed imports`

## MODIFIED Requirements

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

### Requirement: Apply adopts only the sealed imports
Apply SHALL NOT be how an existing object gets into a stage's state unless that object was
sealed with its description (spec `stage-import`). When the approved plan imports any object, or
the new plan imports an object not sealed, the command SHALL stop before comparing the plans,
before any write access is obtained and before anything is applied, naming the stage and every
such object and saying that an import needs a description and a new Plan.

#### Scenario: The new plan adopts an object
- **WHEN** a valid apply is made but the new plan also imports `google_folder.audit` (`importing` with id `folders/456`), with no other change to it, and no import was sealed
- **THEN** it stops with a message that contains `nothing was applied to stage 1-resman`, `would adopt google_folder.audit` and `needs a description`
- **AND** nothing is applied and `GITHUB_STEP_SUMMARY` is unchanged

#### Scenario: The approved plan adopts an object
- **WHEN** a valid apply is made but both the approved plan and the new plan also import `google_folder.audit` with id `folders/456`
- **THEN** it stops with a message that contains `nothing was applied to stage 1-resman` and `would adopt google_folder.audit`
- **AND** nothing is applied

#### Scenario: Stage 2 gets no write access for a plan that adopts
- **WHEN** a valid stage 2 apply is made but the new plan also imports `module.repos.github_repository.repo["loom"]`, which was not sealed
- **THEN** it stops with a message that contains `nothing was applied to stage 2-workloads` and `would adopt module.repos.github_repository.repo["loom"]`
- **AND** no write token is made, nothing is applied, and each token the fake GitHub API made was revoked
