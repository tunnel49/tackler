# app-permissions Specification

## Purpose

What each of Tackler's GitHub Apps may do: exactly the permissions its module's work needs from
GitHub, and a readonly App that reads what the module Apps manage, but no repository's files.

## Requirements

### Requirement: Each App holds exactly what its module needs

Each module App's manifest in `config/github/apps/` SHALL grant exactly the permissions its
module's GitHub requests need, as GitHub documents them, and nothing more:

| Manifest | Permissions |
|---|---|
| `repos.json` | `administration: write`, `contents: read`, `metadata: read` |
| `labels.json` | `issues: write`, `metadata: read` |
| `planning.json` | `issue_types: write`, `organization_projects: write`, `metadata: read` |

#### Scenario: The repos App can create a repository from a template
- **WHEN** `config/github/apps/repos.json` is read
- **THEN** its permissions are exactly `administration: write`, `contents: read` and `metadata: read`, which GitHub requires to create an organization repository from a template repository

#### Scenario: The planning App is unchanged
- **WHEN** `config/github/apps/planning.json` is read
- **THEN** its permissions are exactly `issue_types: write`, `organization_projects: write` and `metadata: read`

#### Scenario: The labels App is unchanged
- **WHEN** `config/github/apps/labels.json` is read
- **THEN** its permissions are exactly `issues: write` and `metadata: read`

### Requirement: The readonly App reads all that a module App can but files

The readonly App's manifest SHALL hold, at `read`, every permission of every module App's
manifest but `contents`, and nothing else. A module's read credential SHALL be asked for the
read half of its App's permissions without `contents`: a repository's files are read only when a
repository is created from a template.

#### Scenario: Every module permission but contents is on the readonly App
- **WHEN** the manifests in `config/github/apps/` are read
- **THEN** each permission of `repos.json`, `labels.json` and `planning.json` but `contents` is in `readonly.json`, and `contents` isn't

#### Scenario: The readonly App holds nothing else
- **WHEN** the manifests in `config/github/apps/` are read
- **THEN** every permission of `readonly.json` is held by `repos.json`, `labels.json` or `planning.json`, and each is at `read`

#### Scenario: A module permission missing from the readonly App is named
- **WHEN** a copy of the manifests is read in which `labels.json` holds `issues: write` and `readonly.json` holds no `issues`
- **THEN** the check fails and names `issues` and `labels.json`

#### Scenario: No read credential can read files
- **WHEN** a valid stage 2 apply (spec `stage-apply`) is made with a `repos.json` that holds `contents: read`
- **THEN** every token of the readonly App was asked for without `contents`, and the stage is applied
