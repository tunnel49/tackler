## ADDED Requirements

### Requirement: Stage 2 plans the configured fields
For each of a project's `fields` in `config/github/projects.yaml`, stage 2 SHALL plan one
single-select field of that project with the listed name and options, in the listed order, and none
for a project that lists none. It SHALL make a field before the project's views, which can be
grouped by it.

#### Scenario: A listed field is planned
- **WHEN** stage 2 is planned with the test inputs and a `config/github/projects.yaml` whose `board` (number 7) lists the field `size` (`Size`) with the options `Small` (`green`, `A day`) and `Large` (`red`), and whose `plain` (number 8) lists none
- **THEN** exactly one field is planned, for project 7: `Size` with `Small`, then `Large`, as listed, the latter with an empty description

#### Scenario: The Weave project's field PR kind is configured
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/projects.yaml`
- **THEN** exactly one field is planned: `PR kind` of project 2, with the options `Decision`, `Design`, `Code` and `Other`, in that order

#### Scenario: The field is made before the views grouped by it
- **WHEN** stage 2's `planning` module is applied with Tackler's provider and the repository's `import` blocks against the fake GitHub API, in which `tunnel49` has project 2 as described, without the field `PR kind`
- **THEN** the field `PR kind` is made before the views `Pull requests` and `Needs approval`

### Requirement: A field taken out of the configuration stays on GitHub
Taking a field out of the configuration, alone or with its project, SHALL make stage 2 forget it and
SHALL leave the field on GitHub with its options, since deleting it would lose its value on every item.

#### Scenario: A field taken out stays on GitHub
- **WHEN** stage 2 is applied with Tackler's provider against the fake GitHub API with the field of "A listed field is planned", then applied again without it
- **THEN** the second apply made no write to the field, and project 7 keeps `Size` with its options

## MODIFIED Requirements

### Requirement: Stage 2 plans the configured Status options and views
For each project in `config/github/projects.yaml` that lists `status_options`, stage 2 SHALL plan
them, in the listed order, for that project; for each of its `views`, one view of that project with
the listed name, layout, filter (empty when left out) and grouping. It SHALL plan none for a
project that lists none.

#### Scenario: Listed Status options and views are planned
- **WHEN** stage 2 is planned with the test inputs and a `config/github/projects.yaml` whose `board` (number 7) lists the Status options `Todo` (`blue`, `Ready`) and `Done` (`green`) and the views `lanes` (`Lanes`, a `board` with the columns `Status`) and `open` (`Open`, a `table` with the filter `is:open`, grouped by `Type`), and whose `plain` (number 8) lists neither
- **THEN** exactly one set of Status options is planned, for project 7: `Todo`, then `Done`, as listed, the latter with an empty description
- **AND** exactly two views are planned, both for project 7: `Lanes` and `Open`, as listed, `Lanes` with an empty filter

#### Scenario: The Weave project's Status options and views are configured
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/projects.yaml`
- **THEN** project 2's Status options are planned as `Backlog`, `Todo`, `In progress`, `In review`, `Done`, `Not planned` and `Duplicate`, in that order
- **AND** exactly four views are planned, all for project 2: `Board`, a board with the filter `is:issue -status:"In review","Not planned",Duplicate` and the columns `Status`, `By type`, a table with the filter `is:open`, grouped by `Type`, `Pull requests`, a board with the filter `is:pr is:open status:"In progress","In review" OR is:pr status:Done updated:>=@today-1d`, the columns `Status` and grouped by `PR kind`, and `Needs approval`, a table with the filter `is:pr is:open status:"In review" -reviews:approved`, grouped by `PR kind`

### Requirement: The By type view is replaced once
GitHub doesn't show that a view is grouped by the issue type. Stage 2 SHALL therefore adopt the
live Weave project's view `By type` with an `import` block and a description without a grouping,
and replace it with the configured one, so that no second view of that name is made.

#### Scenario: The By type view is planned to be replaced
- **WHEN** stage 2 is planned with the test inputs, the repository's configuration and refresh off, against a state that holds the Weave project's objects as their descriptions give them
- **THEN** the plan proposes to replace the view `By type`, to change the filter of the view `Board` and to create the field `PR kind` and the views `Pull requests` and `Needs approval`, and no other change to a GitHub Project

#### Scenario: The By type view is imported and replaced
- **WHEN** stage 2's `planning` module is planned and applied with Tackler's provider and the repository's `import` blocks against the fake GitHub API, in which `tunnel49` has project 2 as described, its view `By type` grouped by `Type`
- **THEN** the plan imports the view, reading exactly the described attributes, and agrees with the plan of "The By type view is planned to be replaced", as Apply compares them
- **AND** project 2 has afterwards one view `By type`, grouped by `Type`, and a plan that reads the live objects proposes no change
