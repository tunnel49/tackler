## MODIFIED Requirements

### Requirement: Stage 0 makes the image repository
Stage 0 SHALL make one Artifact Registry repository for Docker images, named `tackler`, in the
seed project and the region. The repository and every grant on it SHALL be made only after the
grant of `roles/artifactregistry.admin` on the seed project to `iac-org-rw`, which
applies stage 0 and may receive that role in the same run.

#### Scenario: The image repository is planned
- **WHEN** stage 0 is planned with the test inputs
- **THEN** a Docker repository `tackler` is planned in project `t49-seedaa`, location `europe-north1`

#### Scenario: The repository waits for stage 0's own Artifact Registry role
- **WHEN** stage 0's dependency graph is read with the test inputs
- **THEN** the repository `tackler` and every grant on it come after the grant of `roles/artifactregistry.admin` on the seed project to `iac-org-rw`
