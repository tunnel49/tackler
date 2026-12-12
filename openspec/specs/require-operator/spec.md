# require-operator Specification

## Purpose

Stop a privileged run, before anything else in it uses a credential, unless the person who
started it is an Admin or Maintainer of the repository (main's operator check, kept for Apply).

Conventions used in the scenarios below. "A valid check" is `require-operator`, run with the
settings that name the repository `tunnel49/tackler`, the person who started the run `octo`, the
GitHub API's address and the job's GitHub token `ghs_example` (their names are in design.md);
the GitHub API is a fake that serves the roles a scenario describes and records every request,
and `octo`'s role on `tunnel49/tackler` is `admin` unless the scenario says otherwise.
"Stopped" means: exit code 1, and one line on stderr that starts with `::error::` and names the
cause. The command runs no program.

## Requirements

### Requirement: Check the person who started the run with `require-operator`
The command `require-operator` SHALL take no argument and no flag, and SHALL exit 0 only when
the person who started the run may go on; every other outcome is stopped.

#### Scenario: An operator is let through
- **WHEN** a valid check is made
- **THEN** the command exits 0 and stdout names `octo`, `tunnel49/tackler` and the role `admin`

#### Scenario: Wrong arguments to require-operator
- **WHEN** the command is run as `require-operator octo` or `require-operator --user=octo`
- **THEN** it exits 2 and prints a usage line `usage: require-operator` on stderr
- **AND** it makes no request to GitHub

#### Scenario: A setting is missing for the operator check
- **WHEN** a valid check is made without the person who started the run, or without the token
- **THEN** it is stopped with one message that names the missing setting
- **AND** no request is made to GitHub

### Requirement: Only an Admin or Maintainer may go on
The command SHALL let through a person whose role on the repository is Admin or Maintain, and
SHALL stop anyone else, a person GitHub doesn't know as a collaborator, and a name that is not a
GitHub user's login (such as a bot's), saying who was stopped, their role, and the roles needed.

#### Scenario: A Maintainer is let through
- **WHEN** a valid check is made and `octo`'s role is `maintain`
- **THEN** the command exits 0

#### Scenario: Someone without the role is stopped
- **WHEN** a valid check is made and `octo`'s role is `write`, `triage` or `read`
- **THEN** it is stopped with a message that contains `octo is not an operator of tunnel49/tackler`, the role, and `needs admin or maintain`

#### Scenario: Someone GitHub doesn't know is stopped
- **WHEN** a valid check is made and the fake answers the role of `octo` with status 404
- **THEN** it is stopped with a message that contains `octo is not an operator of tunnel49/tackler` and `none`

#### Scenario: A bot is stopped without asking
- **WHEN** a valid check is made with the person who started the run being `github-actions[bot]`
- **THEN** it is stopped with a message that contains `is not an operator of tunnel49/tackler`
- **AND** no request is made to GitHub

### Requirement: Only the person's role is read, with the job's token
`require-operator` SHALL read from GitHub only the role of the person who started the run on the
repository, with the job's GitHub token, and SHALL make no other request, run no program and use
no other credential. It SHALL NOT print the token.

#### Scenario: Only the role is read
- **WHEN** a valid check is made
- **THEN** the fake API received exactly one request, a read of `octo`'s permission on `tunnel49/tackler`, made with the token `ghs_example`

#### Scenario: The token is not shown by the operator check
- **WHEN** a valid check is made, and when one is stopped because the role is `read`
- **THEN** `ghs_example` appears nowhere in stdout or stderr

### Requirement: A role that can't be read stops the run
When GitHub's answer can't be read, `require-operator` SHALL stop, saying it can't read the
person's role, rather than let anyone through.

#### Scenario: GitHub can't be read for the role
- **WHEN** a valid check is made and the fake API answers with status 500, or with a body that is not JSON
- **THEN** it is stopped with a message that contains `can't read the role of octo on tunnel49/tackler`
