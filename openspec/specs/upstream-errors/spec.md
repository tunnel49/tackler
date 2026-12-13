# upstream-errors Specification

## Purpose

When gcloud, OpenTofu or the GitHub API fails, the run page and the log say why in the upstream program's own words, so that no failure has to be guessed at, while credentials, secrets and tokens stay hidden.

## Requirements

### Requirement: A failed call shows the upstream reason
When a call to gcloud, OpenTofu or the GitHub API fails, Tackler's command SHALL stop (or warn) with a message that holds the upstream program's own error: its whole standard error, GitHub's status and error message, or why GitHub couldn't be reached. Standard output, credentials, secrets and tokens SHALL never be shown.

#### Scenario: Google's refusal reaches the log
- **WHEN** the App import runs and gcloud refuses to list the key ring, printing `PERMISSION_DENIED` on standard error
- **THEN** the run stops with an `::error::` line that holds gcloud's message

#### Scenario: GitHub's refusal reaches the log
- **WHEN** the operator check asks GitHub for a role and GitHub answers 500 with the message `Server Error`
- **THEN** the run stops with an `::error::` line that holds `500` and `Server Error`

#### Scenario: A message of several lines stays whole
- **WHEN** a stop's message holds line breaks
- **THEN** stderr holds one `::error::` line with every line of the message, the breaks escaped as `%0A`
