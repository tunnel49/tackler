## MODIFIED Requirements

### Requirement: Stage 2 plans the configured labels
For each label that `config/github/labels.yaml` lists under a repository, stage 2 SHALL plan
exactly one label in that repository with the listed name, colour and description (empty when
none is listed), and SHALL plan no other label. A label SHALL carry nothing else: no mark of
Tackler.

#### Scenario: Each configured label is planned
- **WHEN** stage 2 is planned with the test inputs and the test labels
- **THEN** exactly three labels are planned: `tackler:smoke` in `tackler` with colour `0e8a16` and description `Proves the path`, `tackler:other` in `tackler` with colour `1d76db`, and `loom:test` in `loom` with colour `fbca04` and description `A test label`
- **AND** each planned label sets only its repository, name, colour and description

#### Scenario: A label without a description gets an empty one
- **WHEN** stage 2 is planned with the test inputs and the test labels
- **THEN** `tackler:other` is planned with the description `""`

#### Scenario: Main's smoke label stays
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/labels.yaml`
- **THEN** two labels are planned in `tackler`: `tackler:smoke` with colour `c5def5` and description `Created by tackler's first apply; safe to delete`, and `tackler:manual` with colour `d93f0b` and description `Steps only the owner can take, kept by Setup · Plan`, and no other in `tackler`

#### Scenario: Weave has loom's labels for ideas and outdated issues
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/labels.yaml`
- **THEN** exactly two labels are planned in `weave`: `idea` with colour `d876e3` and description `Capture kind Idea, as a label so REST search finds it`, and `outdated` with colour `bfbfbf` and description `No longer matches what was decided; kept as history`

### Requirement: Stage 2 is planned without GitHub
Stage 2 SHALL plan its labels from the configuration and the state alone with Tackler's own
provider, with the placeholder token `none`, sending no request to GitHub.

#### Scenario: Stage 2 is planned with Tackler's provider and no network
- **WHEN** stage 2 is initialised with Tackler's provider built from this repository and a stand-in Google provider handing on the unit `weave`, and planned with the test inputs and `none` as the `repos` module's token, the repository's `config/github/labels.yaml`, `config/github/repos.yaml` and `config/gcp/project-factory/`, an empty state and refresh off, with every network proxy pointing at a closed port and `GITHUB_API_URL` naming the fake GitHub API
- **THEN** the plan succeeds and proposes creating the labels that `config/github/labels.yaml` lists, the repositories to create and the repository settings that `config/github/repos.yaml` lists, the projects that `config/github/projects.yaml` lists with their Status options and views, and nothing else
- **AND** the fake GitHub API received no request
