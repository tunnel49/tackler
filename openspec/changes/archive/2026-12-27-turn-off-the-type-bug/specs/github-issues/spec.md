## MODIFIED Requirements

### Requirement: Stage 2 plans the configured issue types and issue fields
For each of the `types` and `fields` in `config/github/issues.yaml`, the `planning` module of stage 2 SHALL plan exactly
one issue type or single-select issue field of the organization, as listed, and no other. A type SHALL be enabled unless
it is listed as turned off. The plan SHALL send no request to GitHub.

#### Scenario: Listed issue types and fields are planned
- **WHEN** stage 2 is planned with the test inputs and the test issues, with Tackler's provider, an empty state and refresh off
- **THEN** exactly two types are planned, `Chore`, enabled, and `Old`, not enabled and with an empty description, and exactly one field: `Weight` with `Light`, then `Heavy`, as listed, the latter with an empty description
- **AND** the fake GitHub API received no request

#### Scenario: The organization's issue types and fields are configured
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/issues.yaml`
- **THEN** the types `Theme`, `Capture`, `Proposal`, `Story` and `Task` are planned enabled, `Bug` and `Goal` not, and no other type
- **AND** exactly these fields are planned, with their options in this order: `Capture kind` (`Signal`, `Idea`), `Story kind` (`Feature`, `Bug`, `Improvement`), `Task kind` (`Change`, `Chore`), `Size` (`Small`, `Medium`, `Large`, `Extra large`), `Certainty` (`High`, `Medium`, `Low`), `Pillar` (`Intake`, `Building`, `Trust`, `Insight`, `Platform`) and `Behind it` (`Something happened`, `Someone asked`, `Nothing named`)

### Requirement: The live issue types and Capture kind are adopted
Stage 2 SHALL hold an `import` block and a description (spec `stage-import`) for each live issue type it lists, and take
over the live field `Capture kind` by its name. Issues SHALL keep their type and their values. Of these objects, only
a type configured otherwise than it is described SHALL be written to, as `Goal` is, to turn it off. Types and fields that aren't listed SHALL be left as they are.

#### Scenario: The live issue types and Capture kind are taken over
- **WHEN** stage 2's issue types and fields are planned and applied with Tackler's provider and the repository's `import` blocks against the fake GitHub API, in which `tunnel49` has the described types, the type `Signal`, turned off, the field `Capture kind` as configured, with the value `Signal` on issue 1, and the date field `Target date`
- **THEN** the plan imports the seven types, reading exactly the described attributes (apart from their node IDs, which the fake gives), changes only the types configured otherwise than described, `Goal` and `Bug` among them, and agrees with the plan made from the descriptions, as Apply compares them
- **AND** the apply makes the six other fields, updates each of those types once, which turns `Goal` and `Bug` off, and sends no other write
- **AND** issue 1 still has the value `Signal`, `Capture kind`, the type `Signal` and `Target date` are as they were, and a plan that reads the live objects proposes no change
