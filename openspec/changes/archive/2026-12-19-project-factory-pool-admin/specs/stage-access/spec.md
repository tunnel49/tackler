## ADDED Requirements

### Requirement: Stage 2-project-factory's read-write identity holds a role for everything its code makes
For every resource type in `tofu/2-project-factory/`, the roles `config/gcp/org-setup/` gives `project-factory-rw` SHALL include the role Google documents for making that type, on the folder `units` (inherited by each unit project) or, for a project's billing link, on the billing account. Being a project's creator SHALL NOT count as holding a role.

#### Scenario: Every resource type of stage 2-project-factory has its role
- **WHEN** the stage's code and the repository's `config/gcp/org-setup/` are read
- **THEN** every resource type the code declares has a role in Tackler's table of the roles making it needs, and `project-factory-rw` holds each of those roles where the table says

#### Scenario: A resource type without a known role
- **WHEN** the stage's code declares a resource type the table doesn't list
- **THEN** the check fails, naming the type
