# pull-request-description Specification

## Purpose

Pull requests in this repository have a title and description in the layout of tunnel49/loom's
conventions, because the squash commit on `main` is made from them.

## Requirements

### Requirement: Every pull request's title and description are checked by Loom's check
Each pull request SHALL get the check `pr-title / pr-title`, which is Loom's own check of the
conventions, run from tunnel49/loom's `main` so that a change to the conventions reaches this
repository without a change here. It SHALL hold no more access than reading pull requests and
issues.

#### Scenario: The check follows the title and description
- **WHEN** a pull request is opened, reopened or pushed to, or its title or description is edited, or it is in the merge queue
- **THEN** the check `pr-title / pr-title` runs on it, whatever files it changes

#### Scenario: The check can only read
- **WHEN** the check runs
- **THEN** its token can read pull requests and issues and nothing else, and no secret is passed to it

### Requirement: A new pull request starts from the layout the check asks for
The description of a new pull request on GitHub SHALL start from a template with the headings
What, Why, How, Testing and Risks / follow-ups, in that order, that ends with a line to name
the issue it closes.

#### Scenario: The template has the check's headings
- **WHEN** a pull request is opened on GitHub
- **THEN** its description starts with those headings, each on its own line, and its last paragraph is `Closes #` for the issue's number
