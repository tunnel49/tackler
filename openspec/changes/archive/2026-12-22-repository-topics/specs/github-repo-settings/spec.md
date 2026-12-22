## ADDED Requirements

### Requirement: Loom's repositories have the topic loom
Stage 2 SHALL plan the topic `loom`, and no other, on loom and temple, and no topic on tackler,
which loom's own setup must not take for one of its repositories.

#### Scenario: Only Loom's repositories have the topic loom
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `loom` and `temple` each have `topics` holding `loom` only, and those for `tackler` have `topics` empty
