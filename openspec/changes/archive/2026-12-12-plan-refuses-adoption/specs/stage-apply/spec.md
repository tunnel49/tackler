## ADDED Requirements

### Requirement: Apply adopts nothing
Apply SHALL NOT be how an existing object gets into a stage's state. When the approved plan or
the new plan imports any object, the command SHALL stop before comparing the plans, before any
write access is obtained and before anything is applied, naming the stage and every object
either plan imports and saying that adopting needs an approved run that reads the live objects.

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
- **AND** no write token is made, `gandi-write` is not read, nothing is applied, and each token the fake GitHub API made was revoked

## MODIFIED Requirements

### Requirement: Plans that propose the same changes agree
The plans SHALL agree when they create, change, replace, move or delete the same objects, change
the same attributes of each to the same planned values, and change the same outputs. What an
object held before, and attributes neither plan changes, SHALL NOT count. (Plans that import an
object never reach the comparison: requirement "Apply adopts nothing".)

#### Scenario: Changes outside Tackler to what the code doesn't set are ignored
- **WHEN** a valid apply is made, and in the new plan `google_folder.units` was read with another `etag` and `update_time` than the state holds, which neither plan changes, and `google_folder.weave`, which neither plan changes, was read with other `labels` than the state holds
- **THEN** the stage is applied

#### Scenario: An empty map where the state had none is ignored
- **WHEN** a valid apply is made, and `google_folder.units` has no `labels` in the state while the live object has an empty `labels` map, and neither plan changes its `labels`
- **THEN** the stage is applied

#### Scenario: Values known only after apply agree
- **WHEN** a valid apply is made and both plans also create `google_folder.audit` with the same `display_name` and an `id` known only after apply
- **THEN** the stage is applied
