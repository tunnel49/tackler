# app-permissions Specification

## Purpose

What each of Tackler's GitHub Apps may do: exactly the permissions its module's work needs from
GitHub, and a readonly App that can read all that any module App can.

## Requirements

### Requirement: Each App holds exactly what its module needs

Each module App's manifest in `config/github/apps/` SHALL grant exactly the permissions its
module's GitHub requests need, as GitHub documents them, and nothing more:

| Manifest | Permissions |
|---|---|
| `repos.json` | `administration: write`, `actions: read`, `contents: read`, `metadata: read` |
| `labels.json` | `issues: write`, `metadata: read` |
| `planning.json` | `issue_types: write`, `issue_fields: write`, `organization_projects: write`, `metadata: read` |

#### Scenario: The repos App can create a repository from a template and read environments
- **WHEN** `config/github/apps/repos.json` is read
- **THEN** its permissions are exactly `administration: write`, `actions: read`, `contents: read` and `metadata: read`: GitHub requires Contents read to create an organization repository from a template repository, and Actions read to read a repository's environments

#### Scenario: The planning App can manage the org's issue fields
- **WHEN** `config/github/apps/planning.json` is read
- **THEN** its permissions are exactly `issue_types: write`, `issue_fields: write`, `organization_projects: write` and `metadata: read`

#### Scenario: The labels App is unchanged
- **WHEN** `config/github/apps/labels.json` is read
- **THEN** its permissions are exactly `issues: write` and `metadata: read`

### Requirement: The readonly App reads all that a module App can

The readonly App's manifest SHALL hold, at `read` or `write`, every permission of every module
App's manifest, so Plan can read each module through it with the read half of that module's
permissions; and nothing that no module App holds.

#### Scenario: Every module permission is on the readonly App
- **WHEN** the manifests in `config/github/apps/` are read
- **THEN** each permission of `repos.json`, `labels.json` and `planning.json` is in `readonly.json`, at `read`

#### Scenario: The readonly App holds nothing else
- **WHEN** the manifests in `config/github/apps/` are read
- **THEN** every permission of `readonly.json` is held by `repos.json`, `labels.json` or `planning.json`, and each is at `read`

#### Scenario: A module permission missing from the readonly App is named
- **WHEN** a copy of the manifests is read in which `repos.json` holds `contents: read` and `readonly.json` doesn't
- **THEN** the check fails and names `contents` and `repos.json`
