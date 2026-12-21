## MODIFIED Requirements

### Requirement: Maintenance blocks live only in maintenance.tf files
Every `import`, `moved` and `removed` block under `tofu/` SHALL be in a file named
`maintenance.tf`, and every `maintenance.tf` SHALL be in a stage directory (`tofu/<n>-<name>/`)
or a module directory under it, never in a stage's `tests/` or elsewhere. The behaviour tests
SHALL check the repository's `tofu/` against every rule of this spec. A violation SHALL be
named by file and line.

#### Scenario: The repository's stage code meets the rules
- **WHEN** the behaviour tests check the repository's `tofu/`
- **THEN** the check passes, and `tofu/2-workloads/moved.tf` no longer exists

#### Scenario: A moved block in another file is refused
- **WHEN** `tofu/` is checked and `tofu/2-workloads/main.tf` holds a `moved` block on line 12
- **THEN** the check fails with a message that contains `tofu/2-workloads/main.tf:12` and `maintenance.tf`

#### Scenario: An import or removed block in another file is refused
- **WHEN** `tofu/` is checked and `tofu/2-project-factory/units.tf` holds an `import` block, and again with a `removed` block instead
- **THEN** each check fails with a message that names `tofu/2-project-factory/units.tf`, the block's line and `maintenance.tf`

#### Scenario: A commented-out block is not a block
- **WHEN** `tofu/` is checked and `tofu/2-workloads/main.tf` holds `# moved {` and the rest of a `moved` block, every line commented out
- **THEN** the check passes

#### Scenario: A maintenance.tf outside a stage's code is refused
- **WHEN** `tofu/` is checked with a dated `moved` block in `tofu/maintenance.tf`, and again in `tofu/0-org-setup/tests/maintenance.tf`
- **THEN** each check fails with a message that names the file and says a `maintenance.tf` belongs in a stage or module directory
