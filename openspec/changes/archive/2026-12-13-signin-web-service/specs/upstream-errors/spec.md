## ADDED Requirements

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
