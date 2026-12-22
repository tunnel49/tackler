# github-projects Specification

## Purpose

Stage `2-workloads`' GitHub Projects: `config/github/projects.yaml` lists existing projects of the
organization with their title and short description, and stage 2 keeps them so through Tackler's
own provider, never creating or deleting a project and planning without calling GitHub.

In the scenarios, "the test inputs" are `github-repo-settings`' with `none` as the `planning` token
too; "the test projects" list `board` as number 7, titled `Board`, with the short description
`What is next`, and `plain` as number 8, titled `Plain`, with none; "planned" and "applied" use a
stand-in GitHub provider unless a scenario says otherwise.

## Requirements

### Requirement: Stage 2 plans the configured projects
For each project that `config/github/projects.yaml` lists, the `planning` module of stage 2 SHALL
plan exactly one `github_project` with the listed `number`, `title` and `short_description` (empty
when left out), and no other.

#### Scenario: Each configured project is planned
- **WHEN** stage 2 is planned with the test inputs and the test projects
- **THEN** exactly two projects are planned: number 7 titled `Board` with the short description `What is next`, and number 8 titled `Plain` with an empty short description

#### Scenario: The Weave project is configured
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/projects.yaml`
- **THEN** exactly one project is planned: number 2 titled `Weave` with the short description `Planning across loom and the product repos`

### Requirement: A changed project is corrected in place
When a configured project's title or short description changes, stage 2 SHALL plan to update that
project in place, and nothing else.

#### Scenario: A new title updates in place
- **WHEN** stage 2 is applied with the test inputs and the test projects, then planned again with `board`'s title changed to `Roadmap`
- **THEN** the plan updates project `board` in place, changing its title only, and proposes no other change

### Requirement: A project taken out of the configuration is left as it is
Taking a project out of the configuration SHALL make stage 2 forget it and SHALL leave the project
on GitHub unchanged.

#### Scenario: A project taken out is left untouched on GitHub
- **WHEN** stage 2 is applied with Tackler's provider against the fake GitHub API (in which `tunnel49` has projects 7 and 8) with the test projects, then applied again with `plain` taken out of the configuration
- **THEN** the second apply made no write, project 8 keeps its title, and the state no longer holds `plain`

### Requirement: Stage 2 plans projects without GitHub
Stage 2 SHALL plan its projects from the configuration and the state alone with Tackler's own
provider, with the placeholder token `none`, sending no request to GitHub.

#### Scenario: Projects are planned with no request to GitHub
- **WHEN** stage 2 is initialised with Tackler's provider built from this repository and planned with the test inputs, the repository's configuration, an empty state and refresh off, with `GITHUB_API_URL` naming the fake GitHub API
- **THEN** the plan succeeds and proposes project number 2 titled `Weave`
- **AND** the fake GitHub API received no request

### Requirement: The live Weave project is adopted unchanged
Stage 2 SHALL hold an `import` block and a description (spec `stage-import`) for the live Weave
project, with which the project is taken into the state without a write to it.

#### Scenario: The described Weave project plans no change
- **WHEN** stage 2 is planned with the test inputs, the repository's configuration and refresh off, against a state that holds the Weave project as its description gives it
- **THEN** the plan proposes no change to the project

#### Scenario: The Weave project is imported without a write
- **WHEN** stage 2's `planning` module is applied with Tackler's provider and the repository's `import` block against the fake GitHub API, in which `tunnel49` has project 2 with the described title and short description
- **THEN** the plan imports the project with no change, reading exactly the described attributes (apart from the node ID, which the fake gives)
- **AND** no write was sent to GitHub, and the state holds the project
