## ADDED Requirements

### Requirement: A branch's Plan run is titled with the branch
A run of `.github/workflows/plan.yaml` on another branch than `main` SHALL be titled with the
branch's name. A run on `main` SHALL keep the title GitHub gives it.

#### Scenario: The title of a branch's run
- **WHEN** `.github/workflows/plan.yaml` is read as text
- **THEN** its `run-name:` is the ref's name on another ref than `refs/heads/main`, and empty, which gives GitHub's own title, on `refs/heads/main`
