# github-repo-settings Specification

## Purpose

Stage `2-github`'s repository settings: `config/github/repos.yaml` lists repositories with
their settings (deleting merged branches, who may open pull requests, what merge commits take, the
wiki, merge methods, auto-merge, who may open issues), and
stage 2 sets them on those repositories through Tackler's own provider, creating only a repository
configured to be created, leaving a repository taken out of the configuration as it is, and
planning without calling GitHub.

## Requirements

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
- **THEN** exactly seven repository settings are planned, for `tackler`, `loom`, `temple`, `weave`, `starling`, `dialekt` and `samples`, each with `delete_branch_on_merge` true

#### Scenario: Every repository takes pull requests from collaborators only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom`, `temple`, `weave`, `starling`, `dialekt` and `samples` each have `pull_request_creation_policy` `collaborators_only`

### Requirement: A changed setting is corrected in place
When a configured repository's setting changes, stage 2 SHALL plan to update that repository's
settings in place, and nothing else.

#### Scenario: A turned-off setting updates in place
- **WHEN** stage 2 is applied with the test inputs and the test repositories, then planned again with `tackler`'s `delete_branch_on_merge` changed to `false`
- **THEN** the plan updates the settings of `tackler` in place, changing `delete_branch_on_merge` only, and proposes no other change

### Requirement: A repository taken out of the configuration is left as it is
Stage 2 SHALL plan to destroy a repository's settings only when they are in the stage's state
and the repository is no longer in the configuration, and that destroy SHALL leave the
repository and its settings on GitHub unchanged.

#### Scenario: A repository taken out is destroyed in the plan, the others kept
- **WHEN** stage 2 is applied with the test inputs and the test repositories, then planned again with `loom` taken out of the configuration
- **THEN** the plan destroys the settings of `loom` and proposes no other change

#### Scenario: A repository taken out is left untouched on GitHub
- **WHEN** stage 2 is applied with Tackler's provider against the fake GitHub API (in which `tunnel49/tackler` and `tunnel49/loom` exist) with the test repositories, then applied again with `loom` taken out of the configuration
- **THEN** the second apply made no write, `tunnel49/loom` keeps the setting it had, and the state no longer holds `loom`'s settings

### Requirement: Stage 2 plans repository settings without GitHub
Stage 2 SHALL plan its repository settings from the configuration and the state alone with
Tackler's own provider, with the placeholder token `none`, sending no request to GitHub.

#### Scenario: Repository settings are planned with no request to GitHub
- **WHEN** stage 2 is initialised with Tackler's provider built from this repository and a stand-in Google provider handing on the unit `weave`, and planned with the test inputs, the repository's `config/github/repos.yaml`, `config/github/labels.yaml` and `config/gcp/project-factory/`, an empty state and refresh off, with every network proxy pointing at a closed port and `GITHUB_API_URL` naming the fake GitHub API
- **THEN** the plan succeeds and proposes creating the settings of `tackler`, `loom`, `temple`, `weave`, `starling`, `dialekt` and `samples`, each with `delete_branch_on_merge` true
- **AND** the fake GitHub API received no request

### Requirement: Merge commits take the pull request's title and description
On every repository that `config/github/repos.yaml` lists, stage 2 SHALL plan squash and merge
commits that take the pull request's title and description.

#### Scenario: Every repository's merge commits take the pull request's title and description
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom`, `temple`, `weave`, `starling`, `dialekt` and `samples` each have both titles `PR_TITLE` and both messages `PR_BODY`

### Requirement: Only collaborators open issues
On every repository that `config/github/repos.yaml` lists, stage 2 SHALL plan that only
collaborators may open issues.

#### Scenario: Every repository takes issues from collaborators only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom`, `temple`, `weave`, `starling`, `dialekt` and `samples` each have `issue_creation_policy` `collaborators_only`

### Requirement: Loom's repositories have the topic loom
Stage 2 SHALL plan the topic `loom`, and no other, on loom and temple, and no topic on tackler,
weave, starling, dialekt or samples, which loom's own setup must not take for its repositories.

#### Scenario: Only Loom's repositories have the topic loom
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `loom` and `temple` each have `topics` holding `loom` only, and those for `tackler`, `weave`, `starling`, `dialekt` and `samples` have `topics` empty

### Requirement: Stage 2 creates the repositories configured to be created
For each repository that `config/github/repos.yaml` lists with `create`, the `repos` module of
stage 2 SHALL plan exactly one `github_repository` with the listed visibility and template, and
SHALL create it before its settings and rulesets, in the same apply. It SHALL plan no other
repository: one listed without `create` has to exist already. A repository renamed in the configuration,
with a `moved` block in the same change, SHALL be renamed in place.

#### Scenario: Only the repositories with create are planned to be created
- **WHEN** stage 2 is planned with the test inputs and a configuration that lists `tackler` without `create`, `heddle` with `create` public from the template `loom-template`, and `shuttle` with `create` private and no template
- **THEN** exactly two repositories are planned: `heddle`, public, from `loom-template`, and `shuttle`, private, with no template
- **AND** the settings of all three are planned

#### Scenario: A new repository gets its settings and rulesets in the same apply
- **WHEN** stage 2's `repos` module is applied with Tackler's provider and that configuration, with a ruleset `loom-main` for `heddle`, against a fake GitHub API in which `tunnel49/tackler` and the template `tunnel49/loom-template` exist
- **THEN** `tunnel49/heddle` exists, generated from `tunnel49/loom-template`, and `tunnel49/shuttle` exists, private, with a README
- **AND** both have their configured settings, and `heddle` has the ruleset `loom-main` only

#### Scenario: A repository is renamed with its note, not created again
- **WHEN** that apply is done, `shuttle` is renamed to `bobbin` in the configuration, with a `moved` block for the repository and one for its settings, and the stage's `repos` module is planned and applied
- **THEN** the plan updates the repository in place, and creates and deletes none
- **AND** `tunnel49/bobbin` exists, private and with its configured settings, and `tunnel49/shuttle` doesn't

#### Scenario: The repositories weave, starling, dialekt and samples are created public, with a README only
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** exactly four repositories are planned to be created: `weave`, `starling`, `dialekt` and `samples`, all public, with no template

### Requirement: Repositories have no wiki and every merge method, and only loom, dialekt and weave have auto-merge
On every repository that `config/github/repos.yaml` lists, stage 2 SHALL plan the wiki off, and
squash, merge and rebase merges allowed. It SHALL plan auto-merge on for loom, dialekt and weave,
where behaviour tests have to pass before a merge, and off for the others.

#### Scenario: Every repository has no wiki and every merge method, and only loom, dialekt and weave have auto-merge
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom`, `temple`, `weave`, `starling`, `dialekt` and `samples` each have `has_wiki` false, and `allow_squash_merge`, `allow_merge_commit` and `allow_rebase_merge` true
- **AND** `allow_auto_merge` is true for `loom`, `dialekt` and `weave`, and false for `tackler`, `temple`, `starling` and `samples`
