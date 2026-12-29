## ADDED Requirements

### Requirement: The live labels for waiting designs are adopted
Stage 2 SHALL hold an `import` block and a description (spec `stage-import`) for the live label
`needs-approval` of loom and of dialekt, so that the issues that carry it keep it.

#### Scenario: The labels for waiting designs are taken over as they are
- **WHEN** stage 2 is planned with the test inputs, the repository's configuration and refresh off, against a state that holds loom's and dialekt's label `needs-approval` as their descriptions give them
- **THEN** the plan proposes no change to those labels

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
- **THEN** four labels are planned in `tackler`: `tackler:smoke` with colour `c5def5` and description `Created by tackler's first apply; safe to delete`, `tackler:manual` with colour `d93f0b` and description `Steps only the owner can take, kept by Setup · Plan`, `⭐focus` with colour `fbca04` and description `Key to the current focus, so it comes first`, and `needs-approval` with colour `d4c5f9` and description `Its design waits for a person's approval`, and no other in `tackler`

#### Scenario: Weave has loom's labels for ideas, outdated issues, the focus and waiting designs
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/labels.yaml`
- **THEN** exactly four labels are planned in `weave`: `idea` with colour `d876e3` and description `Capture kind Idea, as a label so REST search finds it`, `outdated` with colour `bfbfbf` and description `No longer matches what was decided; kept as history`, `⭐focus` with colour `fbca04` and description `Key to the current focus, so it comes first`, and `needs-approval` with colour `d4c5f9` and description `Its design waits for a person's approval`
