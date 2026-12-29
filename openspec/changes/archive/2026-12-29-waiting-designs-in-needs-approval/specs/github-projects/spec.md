## MODIFIED Requirements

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
- **THEN** project 2's Status options are planned as `Backlog`, `Todo`, `In progress`, `In review`, `Done`, `Not planned` and `Duplicate`, in that order
- **AND** exactly five views are planned, all for project 2: `Board`, a board with the filter `is:issue -status:"In review","Not planned",Duplicate` and the columns `Status`, `By type`, a table with the filter `is:open`, grouped by `Type`, `Pull requests`, a board with the filter `is:pr is:open status:"In progress","In review" OR is:pr status:Done updated:>=@today-1d`, the columns `Status` and grouped by `PR kind`, `Needs approval`, a table with the filter `is:pr is:open status:"In review" -reviews:approved OR is:issue is:open label:needs-approval`, grouped by `PR kind`, and `Starred`, a table with the filter `is:open label:⭐focus`
- **AND** the views are planned to show, in this order: `Board` `Title`, `Labels`, `Linked pull requests` and `Sub-issues progress`; `By type` `Title`, `Labels`, `Status`, `Repository` and `Linked pull requests`; `Pull requests` `Title`, `Labels` and `Reviewers`; `Needs approval` `Title`, `Labels`, `Repository` and `Reviewers`; `Starred` `Title`, `Labels`, `Status`, `Repository` and `Reviewers`
