## ADDED Requirements

### Requirement: A stage reads only its inputs and what an earlier stage hands on while it is planned
No stage's code SHALL read Google Cloud, GitHub or Gandi while it is planned. What a stage needs
to know about existing objects SHALL come from its inputs or from values an earlier stage hands
on in the state bucket.

#### Scenario: Stage 0 has no data source
- **WHEN** the code under `tofu/0-bootstrap/` is read
- **THEN** it declares no data source of the Google, GitHub or Gandi providers

#### Scenario: Stage 1 reads only what stage 0 handed on
- **WHEN** the code under `tofu/1-resman/` is read
- **THEN** its only data source of the Google, GitHub or Gandi providers reads the object `outputs/0-bootstrap.json` of the state bucket its inputs name

#### Scenario: Stage 2 reads only what stage 0 hands on
- **WHEN** the code under `tofu/2-project-factory/` is read, its modules included
- **THEN** its only data source of the Google, GitHub or Gandi providers or of Tackler's own provider reads the object `outputs/0-bootstrap.json` of the state bucket its inputs name

#### Scenario: The seed project's number comes from an input
- **WHEN** stage 0 is planned with the test inputs, whose seed project number is `123456789012`
- **THEN** every planned grant to the `plan` environment or to approved runs names the identity pool under `projects/123456789012/`

#### Scenario: A missing input stops the plan
- **WHEN** stage 0 is planned with the test inputs but without the seed project number
- **THEN** the plan fails naming the missing input, and nothing is planned

## REMOVED Requirements

### Requirement: A stage reads only its inputs and handed-on values while it is planned
**Reason**: Renamed with its stage 2 scenario: stage 2 reads what stage 0 hands on (tackler#230).
**Migration**: "A stage reads only its inputs and what an earlier stage hands on while it is planned", same scenarios but stage 2's.
