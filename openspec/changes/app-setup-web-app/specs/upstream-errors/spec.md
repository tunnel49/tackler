## ADDED Requirements

### Requirement: The console shows the upstream reason
When a request of the App console to GitHub, to Google or to the console service's sign-in exchange
fails, the console SHALL show, beside what it was doing, the answer's status and the upstream's own
error message (GitHub's message, Google's error status and message, or the exchange's message), or
why the request couldn't be made, and never a token, code or secret. A check whose read failed SHALL
show as unknown with that message, never as ready or not ready.

#### Scenario: GitHub's refusal is shown
- **WHEN** the console is signed in and GitHub answers 403 with the message `Resource not accessible by integration` when the organization's installations are read
- **THEN** the console shows `403` and `Resource not accessible by integration` beside the installation checks, and shows them as unknown

#### Scenario: Google's refusal is shown
- **WHEN** the console is signed in and Cloud KMS answers 403 `PERMISSION_DENIED` with the message `Permission 'cloudkms.cryptoKeys.list' denied` when the key ring's keys are listed
- **THEN** the console shows `PERMISSION_DENIED` and that message beside the key checks, and shows them as unknown

#### Scenario: A failed import start is shown
- **WHEN** the console starts `Setup · Import an App key` and GitHub answers 422 with the message `Workflow does not have 'workflow_dispatch' trigger`
- **THEN** the console shows `422` and that message, still shows the code with a link to start the workflow by hand, and doesn't show the import as started
