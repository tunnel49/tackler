## REMOVED Requirements

### Requirement: Repositories have no wiki and every merge method, and only loom has auto-merge
**Reason**: every repository with a merge queue gets auto-merge.
**Migration**: replaced by "Repositories have no wiki and every merge method, and all but tackler have auto-merge".

## MODIFIED Requirements

### Requirement: Stage 2 plans the configured repository settings
For each repository that `config/github/repos.yaml` lists, the `repos` module of stage 2 SHALL
plan exactly one `github_repository_settings` with the listed settings, and no other. (In the scenarios, "the test inputs" are `github-labels`' with
`none` as the `repos` token too; "the test repositories" list `tackler` with
`delete_branch_on_merge` `true` and `loom` with it `false`;
"planned" and "applied" use a stand-in GitHub provider unless a scenario says otherwise.)

#### Scenario: Each configured repository's settings are planned
- **WHEN** stage 2 is planned with the test inputs and the test repositories
- **THEN** exactly two repository settings are planned: for `tackler` with `delete_branch_on_merge` true, and for `loom` with `delete_branch_on_merge` false
- **AND** each sets only its repository and `delete_branch_on_merge`, and no `pull_request_creation_policy`

#### Scenario: Every repository deletes merged branches
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** exactly eight repository settings are planned, for `tackler`, `loom`, `loom-e2e`, `temple`, `weave`, `starling`, `dialekt` and `samples`, each with `delete_branch_on_merge` true

#### Scenario: Every repository takes pull requests from collaborators only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom`, `loom-e2e`, `temple`, `weave`, `starling`, `dialekt` and `samples` each have `pull_request_creation_policy` `collaborators_only`

### Requirement: Stage 2 plans repository settings without GitHub
Stage 2 SHALL plan its repository settings from the configuration and the state alone with
Tackler's own provider, with the placeholder token `none`, sending no request to GitHub.

#### Scenario: Repository settings are planned with no request to GitHub
- **WHEN** stage 2 is initialised with Tackler's provider built from this repository and a stand-in Google provider handing on the unit `weave`, and planned with the test inputs, the repository's `config/github/repos.yaml`, `config/github/labels.yaml` and `config/gcp/project-factory/`, an empty state and refresh off, with every network proxy pointing at a closed port and `GITHUB_API_URL` naming the fake GitHub API
- **THEN** the plan succeeds and proposes creating the settings of `tackler`, `loom`, `loom-e2e`, `temple`, `weave`, `starling`, `dialekt` and `samples`, each with `delete_branch_on_merge` true
- **AND** the fake GitHub API received no request

### Requirement: Merge commits take the pull request's title and description
On every repository that `config/github/repos.yaml` lists, stage 2 SHALL plan squash and merge
commits that take the pull request's title and description.

#### Scenario: Every repository's merge commits take the pull request's title and description
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom`, `loom-e2e`, `temple`, `weave`, `starling`, `dialekt` and `samples` each have both titles `PR_TITLE` and both messages `PR_BODY`

### Requirement: Only collaborators open issues
On every repository that `config/github/repos.yaml` lists, stage 2 SHALL plan that only
collaborators may open issues.

#### Scenario: Every repository takes issues from collaborators only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom`, `loom-e2e`, `temple`, `weave`, `starling`, `dialekt` and `samples` each have `issue_creation_policy` `collaborators_only`

### Requirement: Loom's repositories have the topic loom
Stage 2 SHALL plan the topic `loom`, and no other, on loom, loom-e2e and temple, and no topic on tackler,
weave, starling, dialekt or samples, which loom's own setup must not take for its repositories.

#### Scenario: Only Loom's repositories have the topic loom
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `loom`, `loom-e2e` and `temple` each have `topics` holding `loom` only, and those for `tackler`, `weave`, `starling`, `dialekt` and `samples` have `topics` empty

## ADDED Requirements

### Requirement: Repositories have no wiki and every merge method, and all but tackler have auto-merge
On every repository that `config/github/repos.yaml` lists, stage 2 SHALL plan the wiki off, and
squash, merge and rebase merges allowed. It SHALL plan auto-merge on for
those whose `main` has a merge queue, and off for tackler, which has none.

#### Scenario: Every repository has no wiki and every merge method, and all but tackler have auto-merge
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom`, `loom-e2e`, `temple`, `weave`, `starling`, `dialekt` and `samples` each have `has_wiki` false, and `allow_squash_merge`, `allow_merge_commit` and `allow_rebase_merge` true
- **AND** `allow_auto_merge` is false for `tackler` and true for each of the others
