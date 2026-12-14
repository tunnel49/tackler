# Spec Delta

## ADDED Requirements

### Requirement: Plan builds the sign-in image from the checked-out code
The Plan workflow SHALL build the sign-in image (spec `signin-image`) from the checked-out
commit before the Google sign-in, so that `stage plan-run` gets its digest, and SHALL push it
nowhere.

#### Scenario: The workflow builds the image before signing in
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** exactly one step builds the sign-in image from the checked-out code, after the step that installs the toolchain and before the step that uses `google-github-actions/auth`
- **AND** no step sets `SIGNIN_IMAGE` from anything but that build, and no step pushes an image or uses a container tool
