## MODIFIED Requirements

### Requirement: A plan ID is read as people type it
A plan ID SHALL be the Plan run's number, a dash, and 16 letters from `a` to `p`, so that its
only digits are the run number's and it can't be taken for a card number. Spaces, tabs and line
breaks around it and upper-case letters SHALL be accepted as the same plan ID.

#### Scenario: A pasted plan ID with spaces and upper case is checked
- **WHEN** a valid check is made with the plan ID ` 555-ABCDEFGHIJKLMNOP ` followed by a line break
- **THEN** the command exits 0 and `GITHUB_OUTPUT` holds `run=555`

#### Scenario: A pasted plan ID with spaces and upper case is opened
- **WHEN** a valid open is made with its plan ID in upper case, with spaces before and after it
- **THEN** the command exits 0

### Requirement: Something that is not a plan ID is refused
A value that is not a plan ID SHALL be refused, by `check-run` and by `open`, with a message
that says what a plan ID looks like, before anything is requested or read. A plan ID in the
earlier form, with hexadecimal digits after the dash, is not a plan ID.

#### Scenario: Not a plan ID
- **WHEN** a valid check is made with the plan ID `yes please`, `555`, `555-abcd`, `555-abcdefghijklmnoq`, `abc-abcdefghijklmnop`, `-555-abcdefghijklmnop`, `555-abcdefghijklmnopa` or `555-0123456789abcdef`
- **THEN** it is refused with a message that contains `is not a plan ID` and `<run number>-<16 letters a to p>`
- **AND** no request is made to GitHub

#### Scenario: Not a plan ID when opening
- **WHEN** a valid open is made with the plan ID `yes please`
- **THEN** it is refused with a message that contains `is not a plan ID`
- **AND** nothing is placed under `tofu/`

#### Scenario: A plan ID can't add lines to the log
- **WHEN** a valid check is made with a plan ID made of `x`, a line break and `::warning::injected`
- **THEN** it is refused and stderr holds exactly one line, and no line of stdout or stderr starts with `::warning::`
