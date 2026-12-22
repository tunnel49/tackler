## ADDED Requirements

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
- **AND** exactly two views are planned, both for project 2: `Board`, a board with the columns `Status`, and `By type`, a table with the filter `is:open`, grouped by `Type`

### Requirement: Taking Status options or a view out of the configuration
Taking a project's Status options out of the configuration SHALL leave them on GitHub as they are.
Taking a view out, alone or with its
project, SHALL delete that view and no other.

#### Scenario: Status options taken out stay on GitHub, a view taken out is deleted
- **WHEN** stage 2 is applied with Tackler's provider against the fake GitHub API with the configuration of "Listed Status options and views are planned", then applied again with `board`'s Status options and its view `open` taken out
- **THEN** the second apply made exactly one write, which deleted the view `Open`
- **AND** project 7 keeps its Status options and the view `Lanes`

### Requirement: The By type view is replaced once
GitHub doesn't show that a view is grouped by the issue type. Stage 2 SHALL therefore adopt the
live Weave project's view `By type` with an `import` block and a description without a grouping,
and replace it with the configured one, so that no second view of that name is made.

#### Scenario: The By type view is planned to be replaced
- **WHEN** stage 2 is planned with the test inputs, the repository's configuration and refresh off, against a state that holds the Weave project's objects as their descriptions give them
- **THEN** the plan proposes to replace the view `By type`, and no other change to a GitHub Project

#### Scenario: The By type view is imported and replaced
- **WHEN** stage 2's `planning` module is planned and applied with Tackler's provider and the repository's `import` blocks against the fake GitHub API, in which `tunnel49` has project 2 as described, its view `By type` grouped by `Type`
- **THEN** the plan imports the view, reading exactly the described attributes, and agrees with the plan of "The By type view is planned to be replaced", as Apply compares them
- **AND** project 2 has afterwards one view `By type`, grouped by `Type`, and a plan that reads the live objects proposes no change

## MODIFIED Requirements

### Requirement: The live Weave project is adopted unchanged
Stage 2 SHALL hold an `import` block and a description (spec `stage-import`) for the live Weave
project, for its Status options and for its view `Board`, with which they are taken into the state
without a write to them.

#### Scenario: The described Weave project plans no change
- **WHEN** stage 2 is planned with the test inputs, the repository's configuration and refresh off, against a state that holds the Weave project's objects as their descriptions give them
- **THEN** the plan proposes no change to the project, its Status options or its view `Board`

#### Scenario: The Weave project is imported without a write
- **WHEN** stage 2's `planning` module is applied with Tackler's provider and the repository's `import` blocks against the fake GitHub API, in which `tunnel49` has project 2 with the described title, short description, Status options and views
- **THEN** the plan imports the project, its Status options and its view `Board` with no change, reading exactly the described attributes (apart from the project's node ID, which the fake gives)
- **AND** no write to them was sent to GitHub, and the state holds them
