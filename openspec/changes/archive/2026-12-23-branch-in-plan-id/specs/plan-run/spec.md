## MODIFIED Requirements

### Requirement: The run page shows the plan ID and how to apply it
When the run seals a stage, its "Stage to apply" section SHALL show the plan ID, the name of the run's
branch, a colon, the run's number, a colon and 16 lower-case hexadecimal digits, alone in its own fenced code block so that it can be
copied in one tap; right after that block it SHALL say how to apply it, with a link to Setup ·
Apply's workflow page, and say that it holds only while main has the planned files, whichever commit holds them.

#### Scenario: The plan ID on the run page
- **WHEN** a valid run is made and stage `2-project-factory` has changes
- **THEN** the section that starts with `## Stage to apply: 2-project-factory` holds the line `Plan ID:`, an empty line, then exactly three lines: ```` ``` ````, a line that matches `^main:555:[0-9a-f]{16}$`, and ```` ``` ````
- **AND** after an empty line, the next line is `To apply it, [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.`
- **AND** it holds the line `The plan ID holds only while main has the files planned here (git tree bbbbccccdddd), and for seven days. After that, run Setup · Plan again.`

#### Scenario: The plan ID is shown once
- **WHEN** a valid run is made and stage `2-github` has changes
- **THEN** exactly one line of `GITHUB_STEP_SUMMARY` starts with `Plan ID:`, in the last section, the plan ID appears exactly once in `GITHUB_STEP_SUMMARY`, and it appears nowhere in `GITHUB_OUTPUT`

### Requirement: The plan ID changes with anything sealed
A plan ID SHALL depend only on the run's branch and on what is sealed, so two runs of one branch that seal the same files and record
show the same plan ID, and changing, adding or removing any of it gives a different one.

#### Scenario: The same seal gives the same plan ID
- **WHEN** two valid runs are made in which stage `2-project-factory` has changes, with the same answers from the fakes
- **THEN** both run pages show the same plan ID

#### Scenario: The same files at another commit give the same plan ID
- **WHEN** two valid runs are made in which stage `2-project-factory` has changes, with the same answers from the fakes, one with `GITHUB_SHA=aaaabbbbccccddddeeeeffff0000111122223333` and one with `GITHUB_SHA=1111222233334444555566667777888899990000`
- **THEN** both run pages show the same plan ID

#### Scenario: A different seal gives a different plan ID
- **WHEN** a valid run in which stage `2-project-factory` has changes is made again with exactly one of these different: the saved plan's content, the dependency lock's content, the provider binary's content, an extra file under `.terraform/` left by `tofu init`, the state generation (`1700000000000009`), the modules (`repos` only), the run's number (`556`), or the checkout's tree (`2222333344445555666677778888999900001111`)
- **THEN** its run page shows a different plan ID from the first run's, and for the run's number `556` the plan ID starts with `main:556:`

#### Scenario: Different modules left out give a different plan ID
- **WHEN** a valid run in which stage `2-github` has changes in module `labels` and `config/github/apps/planning.client-id` is missing is made again with the same answers from the fakes but `config/github/apps/repos.client-id` missing too
- **THEN** its run page shows a different plan ID from the first run's

### Requirement: A branch's run page says to merge first
On another branch than `main` (`GITHUB_REF`), the run page SHALL show the plan ID as on `main`, and
SHALL say to merge the branch before starting Apply and what to do when Apply refuses the plan ID.

#### Scenario: The plan ID on a branch's run page
- **WHEN** a valid run is made with `GITHUB_REF=refs/heads/fix/Labels` and stage `2-project-factory` has changes
- **THEN** the section that starts with `## Stage to apply: 2-project-factory` holds the plan ID as on main, but starting with `fix/Labels:555:`, and after an empty line the next line is `To apply it, merge this branch first, then [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.`
- **AND** it holds the line `The plan ID holds only while main has the files planned here (git tree bbbbccccdddd), and for seven days. If Apply refuses it, use the plan ID of main's own Setup · Plan run.`
