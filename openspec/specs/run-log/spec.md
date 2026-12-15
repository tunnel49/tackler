# run-log Specification

## Purpose

A run's summary (its run page) is the overview, and its log is what in-depth troubleshooting
reads; so nothing Tackler's commands report lives only on the run page.

## Requirements

### Requirement: Everything on a run's summary is also in its log
Every section a Tackler command writes to the run's summary SHALL also be written to the run's
log in the same step, as plain text lines: headings as their text, each table row as one line
naming its columns, code blocks as their lines, links as their text and address. The log copy
SHALL hold no value, state or token that the summary doesn't hold, and SHALL not be read by the
runner as a workflow command.

#### Scenario: The Plan run's page is in the log
- **WHEN** Setup · Plan plans the stages and seals a stage with changes
- **THEN** the log holds each stage's section (its name, whether it changes anything, the state generation and the plan's text), the stage to apply, the plan ID and the address of Setup · Apply, as on the run page
- **AND** no line of the log copy is a Markdown heading, fence or table separator

#### Scenario: Apply's page is in the log
- **WHEN** Apply untaints objects and applies stage 2 with write access for some modules, or refuses because the plans differ
- **THEN** the log holds the untainted objects, the modules with write and read access and that the stage was applied, or, when refused, each difference as one line naming the object, its action in each plan and the attributes that differ, as on the run page

#### Scenario: The App import's page is in the log
- **WHEN** the App import imports an App's key
- **THEN** the log holds the App, the key version, the installation address and the client ID file to add, as on the run page

#### Scenario: ci's maintenance listing is in the log
- **WHEN** ci's track finds a maintenance pull request
- **THEN** the log holds that the build and tests are skipped and each block it adds, as on the run page

#### Scenario: A plan line that looks like a workflow command stays text
- **WHEN** a plan's text holds a line starting `::error::`
- **THEN** the log copy holds that line, and the runner reads it as text, not as a command
