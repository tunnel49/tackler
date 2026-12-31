## MODIFIED Requirements

### Requirement: The live Weave project is adopted unchanged
Stage 2 SHALL hold an `import` block and a description (spec `stage-import`) for the live Weave
project, for its Status options and for its view `Board`, with which they are taken into the state.
The project SHALL be adopted without a write to it, its Status options SHALL only be given the one
added since, each described one keeping its identity, and `Board` SHALL only be given its configured
filter and visible fields, never made anew.

#### Scenario: The described Weave project plans no change to the project
- **WHEN** stage 2 is planned with the test inputs, the repository's configuration and refresh off, against a state that holds the Weave project's objects as their descriptions give them
- **THEN** the plan proposes no change to the project, only the configured Status options for its Status options, and only another filter and other visible fields for its view `Board`

#### Scenario: The Weave project is imported with one Status option more
- **WHEN** stage 2's `planning` module is applied with Tackler's provider and the repository's `import` blocks against the fake GitHub API, in which `tunnel49` has project 2 with the described title, short description, Status options and views
- **THEN** the plan imports the project with no change, its Status options with only the option `Draft` added, and its view `Board` with only another filter and other visible fields, reading exactly the described attributes (apart from the project's node ID, which the fake gives)
- **AND** no write to the project was sent to GitHub, one set its Status options, the view `Board` was only updated, and the state holds them

### Requirement: Stage 2 plans the configured Status options and views
For each project in `config/github/projects.yaml` that lists `status_options`, stage 2 SHALL plan
them, in the listed order, for that project; for each of its `views`, one view of that project with
the listed name, layout, filter (empty when left out), grouping and visible fields. It SHALL plan none for a
project that lists none.

#### Scenario: Listed Status options and views are planned
- **WHEN** stage 2 is planned with the test inputs and a `config/github/projects.yaml` whose `board` (number 7) lists the Status options `Todo` (`blue`, `Ready`) and `Done` (`green`) and the views `lanes` (`Lanes`, a `board` with the columns `Status`) and `open` (`Open`, a `table` with the filter `is:open`, grouped by `Type`, showing `Title` and `Labels`), and whose `plain` (number 8) lists neither
- **THEN** exactly one set of Status options is planned, for project 7: `Todo`, then `Done`, as listed, the latter with an empty description
- **AND** exactly two views are planned, both for project 7: `Lanes` and `Open`, as listed, `Lanes` with an empty filter

#### Scenario: The Weave project's Status options and views are configured
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/projects.yaml`
- **THEN** project 2's Status options are planned as `Draft`, `Backlog`, `Todo`, `In progress`, `In review`, `Done`, `Not planned` and `Duplicate`, in that order
- **AND** exactly five views are planned, all for project 2: `Board`, a board with the filter `is:issue -status:Draft,"In review","Not planned",Duplicate` and the columns `Status`, `By type`, a table with the filter `is:open`, grouped by `Type`, `Pull requests`, a board with the filter `is:pr is:open status:"In progress","In review" OR is:pr status:Done updated:>=@today-1d`, the columns `Status` and grouped by `PR kind`, `Needs approval`, a table with the filter `is:pr is:open status:"In review" -reviews:approved OR is:issue is:open label:needs-approval`, grouped by `PR kind`, and `Starred`, a table with the filter `is:open label:⭐focus -status:Draft`
- **AND** the views are planned to show, in this order: `Board` `Title`, `Labels`, `Linked pull requests` and `Sub-issues progress`; `By type` `Title`, `Labels`, `Status`, `Repository` and `Linked pull requests`; `Pull requests` `Title`, `Labels` and `Reviewers`; `Needs approval` `Title`, `Labels`, `Repository` and `Reviewers`; `Starred` `Title`, `Labels`, `Status`, `Repository` and `Reviewers`

### Requirement: The By type view is replaced once
GitHub doesn't show that a view is grouped by the issue type. Stage 2 SHALL therefore adopt the
live Weave project's view `By type` with an `import` block and a description without a grouping,
and replace it with the configured one, so that no second view of that name is made.

#### Scenario: The By type view is planned to be replaced
- **WHEN** stage 2 is planned with the test inputs, the repository's configuration and refresh off, against a state that holds the Weave project's objects as their descriptions give them
- **THEN** the plan proposes to replace the view `By type`, to set the Status options, to change the filter and the visible fields of the view `Board` and to create the field `PR kind` and the views `Pull requests`, `Needs approval` and `Starred`, and no other change to a GitHub Project

#### Scenario: The By type view is imported and replaced
- **WHEN** stage 2's `planning` module is planned and applied with Tackler's provider and the repository's `import` blocks against the fake GitHub API, in which `tunnel49` has project 2 as described, its view `By type` grouped by `Type`
- **THEN** the plan imports the view, reading exactly the described attributes, and agrees with the plan of "The By type view is planned to be replaced", as Apply compares them
- **AND** project 2 has afterwards one view `By type`, grouped by `Type`, and a plan that reads the live objects proposes no change
