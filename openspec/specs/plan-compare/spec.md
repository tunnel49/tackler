# plan-compare Specification

## Purpose

Shows, on every pull request, how it changes what each stage plans compared with where it left
its base branch, and holds a refactor to planning nothing different.

## Requirements

### Requirement: ci compares each stage's plan with the merge base's
On a pull request, ci SHALL plan every stage of the head (each `tofu/<n>-<name>/`) at the pull
request's merge base and at its head, both with the head's planning scenario for that stage
(test inputs and stand-in providers, no call to Google Cloud or GitHub), and its run page and
log SHALL list for each stage the planned objects added, removed or changed, or say that the
stage plans the same.

#### Scenario: A pull request that changes no planned object
- **WHEN** a pull request changes a stage's code without changing what any stage plans
- **THEN** ci passes and its run page and log say, for each stage, that it plans the same at the merge base and at the head

#### Scenario: A pull request that adds, removes and changes planned objects
- **WHEN** a pull request adds one object to a stage, removes another and changes a value a third object's code sets
- **THEN** the run page and log list, under that stage, the first as added, the second as removed and the third as changed, by address

#### Scenario: A stage's scenario with several runs
- **WHEN** a stage's planning scenario plans the stage twice (the whole stage and its bootstrap set) and the pull request changes an object only the whole plan holds
- **THEN** the listing names the run in which the object differs, and says the other run plans the same

### Requirement: The comparison names objects and attributes, never values
The comparison SHALL compare each planned object by its address, its planned actions and the
values its stage's code sets; values a stand-in provider makes up SHALL not count. What ci
writes about a difference SHALL name the object and the attributes that differ, and SHALL hold
no planned value.

#### Scenario: A changed object names the attributes that differ
- **WHEN** a pull request changes the value an object's code sets for one attribute
- **THEN** the listing names that object and that attribute, not the attributes the code doesn't set
- **AND** neither the old nor the new value appears on the run page or in the log

### Requirement: A refactor plans nothing different
A pull request whose title is a Conventional Commit of type `refactor` (with or without a scope
and `!`) SHALL fail ci when any stage plans differently at the head than at the merge base,
with an error naming each object that differs. A pull request of any other type SHALL only be
reported, not fail, for planning differently.

#### Scenario: A refactor that changes a planned object fails
- **WHEN** a pull request titled `refactor(stages)!: tidy` changes a value an object's code sets
- **THEN** ci fails with an error naming the stage and the object

#### Scenario: A refactor that plans the same passes
- **WHEN** a pull request titled `refactor: tidy` changes no planned object
- **THEN** ci passes

#### Scenario: Another type only reports
- **WHEN** a pull request titled `feat: more`, `fix: refactor the labels` or `refactoring: x` adds a planned object
- **THEN** ci lists it and passes

### Requirement: A stage the merge base can't plan is reported
When a stage can't be planned at the merge base (its directory doesn't exist there, or the
head's planning scenario doesn't fit the merge base's code), ci SHALL say so for that stage
with OpenTofu's own message where OpenTofu ran, and SHALL not fail for it, except for a
refactor, which SHALL fail.

#### Scenario: A new stage
- **WHEN** a pull request adds a stage the merge base doesn't have
- **THEN** ci says the stage doesn't exist at the merge base, compares the other stages and passes

#### Scenario: The head's scenario doesn't fit the merge base
- **WHEN** the head's planning scenario gives a stand-in value to an object the merge base's stage doesn't have
- **THEN** ci says the stage can't be planned at the merge base, with OpenTofu's own message, and passes

#### Scenario: A refactor whose stage the merge base can't plan
- **WHEN** a pull request titled `refactor: x` adds a stage, or its scenario doesn't fit the merge base
- **THEN** ci fails, naming the stage

### Requirement: The head must plan every stage
ci SHALL fail when a stage of the head has no planning scenario or can't be planned at the head
with it, with OpenTofu's own message where OpenTofu ran.

#### Scenario: A stage without a planning scenario
- **WHEN** a stage of the head has no planning scenario
- **THEN** ci fails, naming the stage

#### Scenario: A stage the head can't plan
- **WHEN** a stage's code at the head can't be planned with its scenario
- **THEN** ci fails with OpenTofu's own message, naming the stage

### Requirement: ci runs the comparison on a pull request's normal track
ci SHALL run the comparison on every pull request that takes the normal track, and not on a
push or a maintenance pull request; it SHALL read the pull request's title from the event only
through the environment, never written into a script, and SHALL need no permission beyond
reading the repository's contents.

#### Scenario: The comparison step in ci
- **WHEN** ci runs for a pull request on the normal track
- **THEN** it runs the comparison with the pull request's base and head commits and its title in the environment, and the workflow's permissions stay contents: read

#### Scenario: A push compares nothing
- **WHEN** the comparison runs for a push
- **THEN** it plans nothing, writes nothing on the run page and passes
