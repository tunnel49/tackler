# github-issues Specification

## Purpose

The organization's issue types and issue fields: `config/github/issues.yaml` lists them, and stage `2-github` makes them
and keeps them so through Tackler's own provider, planning without calling GitHub and never deleting one there.

In the scenarios, "the test inputs" are `github-projects`'; "the test issues" list the types `chore` (`Chore`, `gray`,
`Upkeep`) and `old` (`Old`, `red`, turned off, no description) and the field `weight` (`Weight`, `How heavy it is`) with
the options `Light` (`green`, `A day`) and `Heavy` (`red`).

## Requirements

### Requirement: Stage 2 plans the configured issue types and issue fields
For each of the `types` and `fields` in `config/github/issues.yaml`, the `planning` module of stage 2 SHALL plan exactly
one issue type or single-select issue field of the organization, as listed, and no other. A type SHALL be enabled unless
it is listed as turned off. The plan SHALL send no request to GitHub. A field's description longer than 100
characters or an option's name longer than 50, which GitHub refuses, SHALL fail the plan.

#### Scenario: Listed issue types and fields are planned
- **WHEN** stage 2 is planned with the test inputs and the test issues, with Tackler's provider, an empty state and refresh off
- **THEN** exactly two types are planned, `Chore`, enabled, and `Old`, not enabled and with an empty description, and exactly one field: `Weight` with `Light`, then `Heavy`, as listed, the latter with an empty description
- **AND** the fake GitHub API received no request

#### Scenario: The organization's issue types and fields are configured
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/issues.yaml`
- **THEN** the types `Theme`, `Capture`, `Proposal`, `Story` and `Task` are planned enabled, `Bug` and `Goal` not, and no other type
- **AND** exactly these fields are planned, with their options in this order: `Capture kind` (`Signal`, `Idea`), `Story kind` (`Feature`, `Bug`, `Improvement`), `Task kind` (`Change`, `Chore`, `Docs`, `Refactoring`, `Design`), `Size` (`Small`, `Medium`, `Large`, `Extra large`), `Certainty` (`High`, `Medium`, `Low`), `Pillar` (`Expand span and batch by improving the machinery`, `Hand over goals, not tasks`, `The agent sees and acts wherever a human can`, `Fix the machinery, not the output`, `Define and enforce the qualities you care about`, `The agent isn't done until the checks pass`, `Value flows faster as span and batch grow`, `Humans spend their time on problems, not reviewing`, `No human reads or writes code`) and `Behind it` (`Something happened`, `Someone asked`, `Nothing named`)

#### Scenario: A text that GitHub would refuse fails the plan
- **WHEN** stage 2 is planned with the test issues, with a description of `Weight` or a name instead of `Heavy` that is as long as GitHub takes, 100 and 50 characters, or one character longer
- **THEN** the plan is made with the longest texts, and fails with a longer one, naming the limit and the field or the option

### Requirement: The live issue types and Capture kind are adopted
Stage 2 SHALL hold an `import` block and a description (spec `stage-import`) for each live issue type it lists, and take
over the live field `Capture kind` by its name. Issues SHALL keep their type and their values. Of these objects, only
a type configured otherwise than it is described SHALL be written to, as `Goal` is, to turn it off. Types and fields that aren't listed SHALL be left as they are.

#### Scenario: The live issue types and Capture kind are taken over
- **WHEN** stage 2's issue types and fields are planned and applied with Tackler's provider and the repository's `import` blocks against the fake GitHub API, in which `tunnel49` has the described types, the type `Signal`, turned off, the field `Capture kind` as configured, with the value `Signal` on issue 1, and the date field `Target date`
- **THEN** the plan imports the seven types, reading exactly the described attributes (apart from their node IDs, which the fake gives), changes only the types configured otherwise than described, `Goal` and `Bug` among them, and agrees with the plan made from the descriptions, as Apply compares them
- **AND** the apply makes the six other fields, updates each of those types once, which turns `Goal` and `Bug` off, and sends no other write
- **AND** issue 1 still has the value `Signal`, `Capture kind`, the type `Signal` and `Target date` are as they were, and a plan that reads the live objects proposes no change

### Requirement: An issue type or field taken out of the configuration stays on GitHub
Taking an issue type or an issue field out of the configuration SHALL make stage 2 forget it, and SHALL leave it on
GitHub as it is, since issues may have it.

#### Scenario: An issue type and a field taken out stay on GitHub
- **WHEN** stage 2 is applied with Tackler's provider against the fake GitHub API with the test issues, then applied again with every type and field taken out
- **THEN** the second apply made no write, `Chore` and `Weight` are as they were, and the state holds neither
