## ADDED Requirements

### Requirement: A stage reads only its inputs and what stage 0 hands on while it is planned
No stage's code SHALL read Google Cloud, GitHub or Gandi while it is planned. What a stage needs
to know about existing objects SHALL come from its inputs or from values stage 0 hands on in
the state bucket.

#### Scenario: Stage 0 has no data source
- **WHEN** the code under `tofu/0-bootstrap/` is read
- **THEN** it declares no data source of the Google, GitHub or Gandi providers

#### Scenario: Stage 2 reads only what stage 0 hands on
- **WHEN** the code under `tofu/2-project-factory/` is read, its modules included
- **THEN** its only data source of the Google, GitHub or Gandi providers or of Tackler's own provider reads the object `outputs/0-bootstrap.json` of the state bucket its inputs name

#### Scenario: The seed project's number comes from an input
- **WHEN** stage 0 is planned with the test inputs, whose seed project number is `123456789012`
- **THEN** every planned grant to the `plan` environment or to approved runs names the identity pool under `projects/123456789012/`

#### Scenario: A missing input stops the plan
- **WHEN** stage 0 is planned with the test inputs but without the seed project number
- **THEN** the plan fails naming the missing input, and nothing is planned

## MODIFIED Requirements

### Requirement: A stage's access is tested without Google Cloud
Each stage's planned grants SHALL be tested with stand-in providers, as part of the behaviour
tests, with no Google, GitHub or Gandi credential and no call to them.

#### Scenario: The stage tests run without credentials
- **WHEN** the behaviour tests run with no Google credential in the environment
- **THEN** the tests of stage 0's planned access run and pass


## REMOVED Requirements

### Requirement: A stage reads only its inputs and what an earlier stage hands on while it is planned
**Reason**: Its stage 1 scenario goes with stage 1 (tackler#175); the rest is kept, unchanged,
as "A stage reads only its inputs and what stage 0 hands on while it is planned".
**Migration**: None.
