# spec-runner Specification

## Purpose

Run a spec's scenarios as Go tests: each scenario's GIVEN/WHEN/THEN/AND steps run through step
definitions registered by the test, so the spec is the test. This spec is itself run that way.

## Requirements

### Requirement: Each scenario runs as a test
The spec runner SHALL read every scenario of a spec and run each one as its own test, named by
the scenario, and SHALL report each scenario as passed or failed.

#### Scenario: Two scenarios run as two tests
- **GIVEN** the spec:
  ```markdown
  ### Requirement: Greeting
  The greeter SHALL greet.

  #### Scenario: Greet once
  - **WHEN** I greet
  - **THEN** I am greeted

  #### Scenario: Greet again
  - **WHEN** I greet
  - **THEN** I am greeted
  ```
- **AND** the step `I greet` is defined
- **AND** the step `I am greeted` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Greet once` passed
- **AND** the scenario `Greet again` passed

### Requirement: Steps run in order through their definitions
The spec runner SHALL run a scenario's steps (GIVEN, WHEN, THEN and AND) one after the other, in
the order the scenario lists them, each through the step definition the test registered for it.

#### Scenario: Every kind of step runs, in order
- **GIVEN** the spec:
  ```markdown
  #### Scenario: All kinds
  - **GIVEN** a start
  - **AND** more start
  - **WHEN** something happens
  - **THEN** a result
  - **AND** another result
  ```
- **AND** the step `a start` is defined
- **AND** the step `more start` is defined
- **AND** the step `something happens` is defined
- **AND** the step `a result` is defined
- **AND** the step `another result` is defined
- **WHEN** the spec is run
- **THEN** the scenario `All kinds` passed
- **AND** the steps ran in this order:
  ```text
  a start
  more start
  something happens
  a result
  another result
  ```

### Requirement: A step's arguments come from the step's text
The spec runner SHALL pass a step's values in backticks to its definition as arguments, in
order, and SHALL match the step to its definition by the step's text with each value in
backticks written as `{}`. A fenced block indented under a step SHALL be passed to the step
whole, and SHALL never be read as part of the spec's own scenarios.

#### Scenario: Values in backticks are the step's arguments
- **GIVEN** the spec:
  ```markdown
  #### Scenario: Arguments
  - **WHEN** `alice` sends `hello`
  ```
- **AND** the step `{} sends {}` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Arguments` passed
- **AND** the step `{} sends {}` got the arguments:
  ```text
  alice
  hello
  ```

#### Scenario: A fenced block under a step is passed to it
- **GIVEN** the spec:
  ````markdown
  #### Scenario: Block
  - **GIVEN** the text:
    ```text
    #### Scenario: Not a scenario
    line two
    ```
  ````
- **AND** the step `the text:` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Block` passed
- **AND** the spec has 1 scenario
- **AND** the step `the text:` got the block:
  ```text
  #### Scenario: Not a scenario
  line two
  ```

### Requirement: A step that can't run fails its scenario
The spec runner SHALL fail a scenario at its first step that has no definition or whose
definition fails, SHALL run none of the scenario's later steps, and SHALL name that step, and the
definition's message when it failed, in the scenario's failure.

#### Scenario: A step with no definition
- **GIVEN** the spec:
  ```markdown
  #### Scenario: Undefined
  - **WHEN** something nobody defined
  - **THEN** a result
  ```
- **AND** the step `a result` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Undefined` failed
- **AND** its failure says `no step definition for "something nobody defined"`
- **AND** the step `a result` did not run

#### Scenario: A step whose definition fails
- **GIVEN** the spec:
  ```markdown
  #### Scenario: Failing
  - **WHEN** it breaks
  - **THEN** a result
  ```
- **AND** the step `it breaks` is defined to fail with `boom`
- **AND** the step `a result` is defined
- **WHEN** the spec is run
- **THEN** the scenario `Failing` failed
- **AND** its failure says `step "it breaks": boom`
- **AND** the step `a result` did not run
