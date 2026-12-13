## ADDED Requirements

### Requirement: Plan builds the console image from the checked-out code
The Plan workflow SHALL build the console image from the checked-out commit before the Google
sign-in, so that stage 0 is planned with that image's digest; nothing is pushed at Plan.

#### Scenario: The workflow builds the console image before signing in
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step runs `build-console`, after the step that installs the toolchain and before the step that uses `google-github-actions/auth`
