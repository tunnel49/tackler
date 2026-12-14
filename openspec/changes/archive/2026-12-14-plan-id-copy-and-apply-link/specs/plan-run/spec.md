## ADDED Requirements

### Requirement: The run knows its repository's address
Before using any stage the run SHALL check `GITHUB_SERVER_URL` (`https://` and a host, nothing
after it) and `GITHUB_REPOSITORY` (`<owner>/<name>`), and SHALL stop naming every one that is
missing or malformed. A valid run has `GITHUB_SERVER_URL=https://github.com` and
`GITHUB_REPOSITORY=tunnel49/tackler`.

#### Scenario: The repository's address is missing or malformed
- **WHEN** a valid run is made with `GITHUB_SERVER_URL` unset and `GITHUB_REPOSITORY=tackler`, or with `GITHUB_SERVER_URL=github.com` and `GITHUB_REPOSITORY` unset
- **THEN** it stops with one message that names both `GITHUB_SERVER_URL` and `GITHUB_REPOSITORY`
- **AND** it uses no stage, even when no stage would have changes

## MODIFIED Requirements

### Requirement: The run page shows the plan ID and how to apply it
When the run seals a stage, its "Stage to apply" section SHALL show the plan ID, the run's number,
a dash and 16 lower-case hexadecimal digits, alone in its own fenced code block so that it can be
copied in one tap; right after that block it SHALL say how to apply it, with a link to Setup ·
Apply's workflow page, and say that it holds only while main stays at the planned commit.

#### Scenario: The plan ID on the run page
- **WHEN** a valid run is made and stage `1-resman` has changes
- **THEN** the section that starts with `## Stage to apply: 1-resman` holds the line `Plan ID:`, an empty line, then exactly three lines: ```` ``` ````, a line that matches `^555-[0-9a-f]{16}$`, and ```` ``` ````
- **AND** after an empty line, the next line is `To apply it, [start Setup · Apply](https://github.com/tunnel49/tackler/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.`
- **AND** it holds the line `The plan ID holds only while main is at aaaabbbbcccc, and for one day. After that, run Setup · Plan again.`

#### Scenario: The plan ID is shown once
- **WHEN** a valid run is made and stage `2-workloads` has changes
- **THEN** exactly one line of `GITHUB_STEP_SUMMARY` starts with `Plan ID:`, in the last section, the plan ID appears exactly once in `GITHUB_STEP_SUMMARY`, and it appears nowhere in `GITHUB_OUTPUT`
