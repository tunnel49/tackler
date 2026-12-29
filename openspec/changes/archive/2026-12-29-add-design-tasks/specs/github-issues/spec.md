## MODIFIED Requirements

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
