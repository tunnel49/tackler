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

### Requirement: The sign-in service shows the upstream reason
When a call of the sign-in service to GitHub, the metadata server or Secret Manager fails, the
page SHALL say what failed and hold the upstream's own message (GitHub's status and error
message, Google's status and message, or why it couldn't be reached), and the log SHALL hold the
same. Codes, tokens, the verifier and the secret SHALL never be shown. Each call SHALL be given
up after 10 seconds without an answer, and that is its reason.

#### Scenario: GitHub refuses the code
- **WHEN** a browser signs in (spec `web-sign-in`) and GitHub's token address answers 200 with `{"error":"bad_verification_code","error_description":"The code passed is incorrect or expired."}`
- **THEN** the page and the log hold `bad_verification_code` and `The code passed is incorrect or expired.`, and no session cookie is set

#### Scenario: GitHub fails to list the installations
- **WHEN** a signed-in browser asks for `GET /` and GitHub answers the installations with 403 and the message `Resource not accessible by integration`
- **THEN** the page still shows `Signed in as owner`, and the page and the log hold `403` and `Resource not accessible by integration`

#### Scenario: Google refuses the secret
- **WHEN** Secret Manager answers the access to the sign-in secret with 403 `PERMISSION_DENIED` and the message `Permission 'secretmanager.versions.access' denied`, and a browser asks for `GET /signin`
- **THEN** the page and the log hold `PERMISSION_DENIED` and that message
- **AND** no request reached GitHub

#### Scenario: The metadata server can't be reached
- **WHEN** the metadata server's address refuses connections and a browser asks for `GET /signin`
- **THEN** the page and the log say the service's Google token couldn't be got and hold the transport's reason

#### Scenario: A revocation that fails is logged
- **WHEN** a signed-in browser signs out and GitHub answers the revocation with 500 and the message `Server Error`
- **THEN** the log holds `500` and `Server Error`, and the session ends anyway

#### Scenario: A session whose token can't be revoked for want of the secret is logged
- **WHEN** a signed-in browser signs out and Secret Manager now answers the access to the sign-in secret with 403 `PERMISSION_DENIED` and the message `Permission 'secretmanager.versions.access' denied`
- **THEN** the log says the token couldn't be revoked and holds `PERMISSION_DENIED` and that message, and not `ghu_example`
- **AND** the session ends anyway

#### Scenario: GitHub's token address answers an error
- **WHEN** a browser signs in and GitHub's token address answers 502 with the body `<html>Bad Gateway</html>`
- **THEN** the page and the log hold `502` and `Bad Gateway`, and no session cookie is set

#### Scenario: GitHub doesn't answer
- **WHEN** a browser signs in and GitHub's token address never answers
- **THEN** the callback answers once the time for a call is up (10 seconds; a shorter one in tests), and the page and the log say that GitHub didn't answer in time
