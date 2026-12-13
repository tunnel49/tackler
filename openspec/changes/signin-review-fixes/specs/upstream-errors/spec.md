## MODIFIED Requirements

### Requirement: The sign-in service shows the upstream reason
When a call of the sign-in service to GitHub, the metadata server or Secret Manager fails, the
log SHALL hold the upstream's own message (GitHub's status and error message, Google's status
and message, or why it couldn't be reached). A page shown to the signed-in approver SHALL say
what failed and hold the same message. A page shown to a visitor without a session SHALL hold
nothing of the upstream's message: it says sign-in isn't available (or the service's own text,
such as that the sign-in App isn't set up), with the time and a reference that the log line with
the message also holds. Codes, tokens, the verifier and the secret SHALL never be shown. Each
call SHALL be given up after 10 seconds without an answer, and that is its reason.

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
