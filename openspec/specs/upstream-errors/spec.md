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
log SHALL hold the upstream's own message, and so SHALL the signed-in approver's page. A page
for a visitor without a session SHALL hold none of it, but say sign-in isn't available (or the
service's own text) with the time and a reference that the log line holds too. Codes, tokens,
the verifier and the secret SHALL never be shown. Each call SHALL be given up after 10 seconds.

#### Scenario: GitHub refuses the code
- **WHEN** a browser signs in (spec `web-sign-in`) and GitHub's token address answers 200 with `{"error":"bad_verification_code","error_description":"The code passed is incorrect or expired."}`
- **THEN** the log holds `bad_verification_code` and `The code passed is incorrect or expired.`, and no session cookie is set
- **AND** the page holds neither, says sign-in isn't available and holds a reference that the log line holds too

#### Scenario: GitHub fails to list the installations
- **WHEN** a signed-in browser asks for `GET /` and GitHub answers the installations with 403 and the message `Resource not accessible by integration`
- **THEN** the page still shows `Signed in as owner`, and the page and the log hold `403` and `Resource not accessible by integration`

#### Scenario: Google refuses the secret
- **WHEN** Secret Manager answers the access to the sign-in secret with 403 `PERMISSION_DENIED` and the message `Permission 'secretmanager.versions.access' denied`, and a browser asks for `GET /signin`
- **THEN** the log holds `PERMISSION_DENIED` and that message
- **AND** the page holds neither, says sign-in isn't available and holds a reference that the log line holds too
- **AND** no request reached GitHub

#### Scenario: The metadata server can't be reached
- **WHEN** the metadata server's address refuses connections and a browser asks for `GET /signin`
- **THEN** the log says the service's Google token couldn't be got and holds the transport's reason
- **AND** the page holds neither, says sign-in isn't available and holds a reference that the log line holds too

#### Scenario: The sign-in App isn't set up, seen without a session
- **WHEN** Secret Manager answers the access to the latest version with 404 `NOT_FOUND` and a browser asks for `GET /signin`
- **THEN** the log holds `NOT_FOUND`, and the page doesn't, but says the sign-in App isn't set up and names `Setup · Import an App key`

#### Scenario: A revocation that fails is logged
- **WHEN** a signed-in browser signs out and GitHub answers the revocation with 500 and the message `Server Error`
- **THEN** the log holds `500` and `Server Error`, and the session ends anyway

#### Scenario: A session whose token can't be revoked for want of the secret is logged
- **WHEN** a signed-in browser signs out and Secret Manager now answers the access to the sign-in secret with 403 `PERMISSION_DENIED` and the message `Permission 'secretmanager.versions.access' denied`
- **THEN** the log says the token couldn't be revoked and holds `PERMISSION_DENIED` and that message, and not `ghu_example`
- **AND** the session ends anyway

#### Scenario: GitHub's token address answers an error
- **WHEN** a browser signs in and GitHub's token address answers 502 with the body `<html>Bad Gateway</html>`
- **THEN** the log holds `502` and `Bad Gateway`, the page holds neither but a reference that the log line holds too, and no session cookie is set

#### Scenario: GitHub doesn't answer
- **WHEN** a browser signs in and GitHub's token address never answers
- **THEN** the callback answers once the time for a call is up (10 seconds; a shorter one in tests), and the log says that GitHub didn't answer in time
