## MODIFIED Requirements

### Requirement: A plan ID is read as people type it
A plan ID SHALL be the Plan run's number, a colon, and 16 hexadecimal digits, so that the run
number's digits and the hash's are never joined into one number as a card number would be. Spaces, tabs and
line breaks around it and upper-case hexadecimal digits SHALL be accepted as the same plan ID.

#### Scenario: A pasted plan ID with spaces and upper case is checked
- **WHEN** a valid check is made with the plan ID ` 555:0123456789ABCDEF ` followed by a line break
- **THEN** the command exits 0 and `GITHUB_OUTPUT` holds `run=555`

#### Scenario: A pasted plan ID with spaces and upper case is opened
- **WHEN** a valid open is made with its plan ID in upper case, with spaces before and after it
- **THEN** the command exits 0

### Requirement: Something that is not a plan ID is refused
A value that is not a plan ID SHALL be refused, by `check-run` and by `open`, with a message
that says what a plan ID looks like, before anything is requested or read. A plan ID in the
earlier form, with a dash in place of the colon, is not a plan ID.

#### Scenario: Not a plan ID
- **WHEN** a valid check is made with the plan ID `yes please`, `555`, `555:0123`, `555:0123456789abcdeg`, `abc:0123456789abcdef`, `:555:0123456789abcdef`, `555:0123456789abcdef0` or `555-0123456789abcdef`
- **THEN** it is refused with a message that contains `is not a plan ID` and `<run number>:<16 hex digits>`
- **AND** no request is made to GitHub

#### Scenario: Not a plan ID when opening
- **WHEN** a valid open is made with the plan ID `yes please`
- **THEN** it is refused with a message that contains `is not a plan ID`
- **AND** nothing is placed under `tofu/`

#### Scenario: A plan ID can't add lines to the log
- **WHEN** a valid check is made with a plan ID made of `x`, a line break and `::warning::injected`
- **THEN** it is refused and stderr holds exactly one line, and no line of stdout or stderr starts with `::warning::`
