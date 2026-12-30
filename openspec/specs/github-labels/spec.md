# github-labels Specification

## Purpose

Stage `2-github`'s issue labels: `config/github/labels.yaml` lists each repository's labels,
and stage 2 makes them match it through Tackler's own provider, deleting only a label it
manages that left the configuration, renaming in place with a rename note, and planning without
calling GitHub.

In the scenarios, "the test inputs" are owner `tunnel49` and the placeholder `none` as the
`labels` module's token. "The test labels" is a labels configuration listing, for repository
`tackler`, `tackler:smoke` (colour `0e8a16`, description `Proves the path`) and `tackler:other`
(colour `1d76db`, no description), and for repository `loom`, `loom:test` (colour `fbca04`,
description `A test label`). "Planned" means planned with a stand-in GitHub provider unless a
scenario says otherwise; "applied" means planned and applied with it, so the state holds what
was planned.

## Requirements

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
- **THEN** four labels are planned in `tackler`: `tackler:smoke` with colour `c5def5` and description `Created by tackler's first apply; safe to delete`, `tackler:manual` with colour `d93f0b` and description `Steps only the owner can take, kept by Setup · Plan`, `⭐focus` with colour `fbca04` and description `Key to the current focus, so it comes first`, and `needs-approval` with colour `d4c5f9` and description `Its design waits for a person's approval`, and no other in `tackler`

#### Scenario: Weave has loom's labels for ideas, outdated issues, the focus and waiting designs
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/labels.yaml`
- **THEN** exactly four labels are planned in `weave`: `idea` with colour `d876e3` and description `Capture kind Idea, as a label so REST search finds it`, `outdated` with colour `bfbfbf` and description `No longer matches what was decided; kept as history`, `⭐focus` with colour `fbca04` and description `Key to the current focus, so it comes first`, and `needs-approval` with colour `d4c5f9` and description `Its design waits for a person's approval`

### Requirement: A changed label is corrected in place
When a configured label's colour or description changes, stage 2 SHALL plan to update that
label in place, and nothing else.

#### Scenario: A new colour updates the label in place
- **WHEN** stage 2 is applied with the test inputs and the test labels, then planned again with `tackler:smoke`'s colour changed to `ff0000`
- **THEN** the plan updates `tackler:smoke` in place, changing its colour only, and proposes no other change

### Requirement: Only a label taken out of the configuration is deleted
Stage 2 SHALL plan to delete a label only when it is in the stage's state and no longer in the
configuration.

#### Scenario: A label taken out is deleted, the others kept
- **WHEN** stage 2 is applied with the test inputs and the test labels, then planned again with `loom:test` taken out of the configuration
- **THEN** the plan deletes `loom:test` and proposes no other change

### Requirement: A label is renamed in place with a rename note
A label's new name in the configuration, made together with a rename note in stage 2's code
that maps the old entry to the new one, SHALL rename the label in place. The labels
configuration SHALL say that a rename needs its note in the same change, and what happens
without one.

#### Scenario: A rename with its note renames in place
- **WHEN** stage 2 is applied with the test inputs and the test labels, then planned again with `tackler:smoke` renamed to `tackler:proof` in the configuration and a rename note from the old entry to the new one
- **THEN** the plan updates the label in place, changing its name only, and deletes and creates no label

#### Scenario: The configuration says how to rename
- **WHEN** `config/github/labels.yaml` is read as text
- **THEN** it says that renaming a label needs a `moved` block in `tofu/2-github/` in the same change, and that without one the label is deleted and created again and comes off every issue

### Requirement: Stage 2 is planned without GitHub
Stage 2 SHALL plan its labels from the configuration and the state alone with Tackler's own
provider, with the placeholder token `none`, sending no request to GitHub.

#### Scenario: Stage 2 is planned with Tackler's provider and no network
- **WHEN** stage 2 is initialised with Tackler's provider built from this repository and a stand-in Google provider handing on the unit `weave`, and planned with the test inputs and `none` as the `repos` module's token, the repository's `config/github/labels.yaml`, `config/github/repos.yaml` and `config/gcp/project-factory/`, an empty state and refresh off, with every network proxy pointing at a closed port and `GITHUB_API_URL` naming the fake GitHub API
- **THEN** the plan succeeds and proposes creating the labels that `config/github/labels.yaml` lists, the repositories to create and the repository settings that `config/github/repos.yaml` lists, the projects that `config/github/projects.yaml` lists with their Status options, fields and views, the issue types and issue fields that `config/github/issues.yaml` lists, and nothing else
- **AND** the fake GitHub API received no request

### Requirement: loom's label for the focus is adopted
Stage 2 SHALL hold an `import` block and a description (spec `stage-import`) for loom's live label
`⭐focus`, so that the issues and pull requests that carry it keep it.

#### Scenario: loom's label for the focus is taken over as it is
- **WHEN** stage 2 is planned with the test inputs, the repository's configuration and refresh off, against a state that holds loom's label `⭐focus` as its description gives it
- **THEN** the plan proposes no change to that label

### Requirement: The live labels for waiting designs are adopted
Stage 2 SHALL hold an `import` block and a description (spec `stage-import`) for the live label
`needs-approval` of loom and of dialekt, so that the issues that carry it keep it.

#### Scenario: The labels for waiting designs are taken over as they are
- **WHEN** stage 2 is planned with the test inputs, the repository's configuration and refresh off, against a state that holds loom's and dialekt's label `needs-approval` as their descriptions give them
- **THEN** the plan proposes no change to those labels
