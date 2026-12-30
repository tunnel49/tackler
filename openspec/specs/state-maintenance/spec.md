# state-maintenance Specification

## Purpose

State maintenance as committed code: where OpenTofu's `import`, `moved` and `removed` blocks
live and what each must say, and ci's separate, lighter track for a pull request that only adds
them.

In the scenarios, "`tofu/` is checked" means the maintenance rules are run on a tree's `tofu/`
directory, as the behaviour tests run them on the repository and ci's maintenance track runs
them on a pull request's head. "A dated comment" is a comment line `# 2026-12-14: <reason>`
directly above a block. "A maintenance pull request" is one whose changed files are all
`maintenance.tf` files under `tofu/`. "The heavy steps" are ci's unit tests, behaviour tests,
OpenSpec validation and actionlint.

## Requirements

### Requirement: Maintenance blocks live only in maintenance.tf files
Every `import`, `moved` and `removed` block under `tofu/` SHALL be in a file named
`maintenance.tf`, and every `maintenance.tf` SHALL be in a stage directory (`tofu/<n>-<name>/`)
or a module directory under it, never in a stage's `tests/` or elsewhere. The behaviour tests
SHALL check the repository's `tofu/` against every rule of this spec. A violation SHALL be
named by file and line.

#### Scenario: The repository's stage code meets the rules
- **WHEN** the behaviour tests check the repository's `tofu/`
- **THEN** the check passes, and `tofu/2-github/moved.tf` no longer exists

#### Scenario: A moved block in another file is refused
- **WHEN** `tofu/` is checked and `tofu/2-github/main.tf` holds a `moved` block on line 12
- **THEN** the check fails with a message that contains `tofu/2-github/main.tf:12` and `maintenance.tf`

#### Scenario: An import or removed block in another file is refused
- **WHEN** `tofu/` is checked and `tofu/2-project-factory/units.tf` holds an `import` block, and again with a `removed` block instead
- **THEN** each check fails with a message that names `tofu/2-project-factory/units.tf`, the block's line and `maintenance.tf`

#### Scenario: A commented-out block is not a block
- **WHEN** `tofu/` is checked and `tofu/2-github/main.tf` holds `# moved {` and the rest of a `moved` block, every line commented out
- **THEN** the check passes

#### Scenario: A maintenance.tf outside a stage's code is refused
- **WHEN** `tofu/` is checked with a dated `moved` block in `tofu/maintenance.tf`, and again in `tofu/0-org-setup/tests/maintenance.tf`
- **THEN** each check fails with a message that names the file and says a `maintenance.tf` belongs in a stage or module directory

### Requirement: A maintenance.tf holds only maintenance blocks
A `maintenance.tf` SHALL hold only `import`, `moved` and `removed` blocks, comments and blank
lines.

#### Scenario: Maintenance blocks, comments and blank lines are accepted
- **WHEN** `tofu/` is checked and `tofu/2-github/maintenance.tf` holds comment lines, blank lines and a dated `moved` block
- **THEN** the check passes

#### Scenario: A resource in a maintenance.tf is refused
- **WHEN** `tofu/` is checked and `tofu/2-project-factory/maintenance.tf` holds a `resource` block on line 4
- **THEN** the check fails with a message that contains `tofu/2-project-factory/maintenance.tf:4` and `resource`

#### Scenario: Any other block in a maintenance.tf is refused
- **WHEN** `tofu/` is checked and `tofu/2-project-factory/maintenance.tf` holds a `locals` block, and again a `variable`, an `output`, a `data` and a `module` block
- **THEN** each check fails with a message that names the file, the line and the block's kind

### Requirement: Each maintenance block is dated with its reason
Each `import`, `moved` and `removed` block SHALL have directly above it a comment whose first
line is `# YYYY-MM-DD: <reason>`, with a real calendar date and a reason that is not empty. More
comment lines MAY follow that line before the block.

#### Scenario: A dated block is accepted
- **WHEN** `tofu/` is checked and the line directly above a `moved` block in `tofu/2-github/maintenance.tf` is `# 2026-12-14: label tackler:smoke renamed to tackler:proof`
- **THEN** the check passes

#### Scenario: More comment lines after the dated line are accepted
- **WHEN** `tofu/` is checked and a block's comment is `# 2026-12-14: rename` followed by two more comment lines, the last directly above the block
- **THEN** the check passes

#### Scenario: A block without a comment is refused
- **WHEN** `tofu/` is checked and a `moved` block on line 7 of `tofu/2-github/maintenance.tf` has a blank line directly above it, or nothing
- **THEN** the check fails with a message that contains `tofu/2-github/maintenance.tf:7` and `# YYYY-MM-DD:`

#### Scenario: A comment without a date is refused
- **WHEN** `tofu/` is checked and the comment directly above a block starts `# rename tackler:smoke`
- **THEN** the check fails with a message that names the file, the block's line and `# YYYY-MM-DD:`

#### Scenario: An impossible date is refused
- **WHEN** `tofu/` is checked and the comment directly above a block starts `# 2026-02-30: rename`, and again `# 2026-13-01: rename`
- **THEN** each check fails with a message that names the file, the block's line and the date

#### Scenario: A date without a reason is refused
- **WHEN** `tofu/` is checked and the comment directly above a block is `# 2026-12-14:` with nothing after it
- **THEN** the check fails with a message that names the file, the block's line and says the reason is missing

### Requirement: Import blocks only in a stage's own directory
An `import` block SHALL be only in the `maintenance.tf` of a stage's own directory
(`tofu/<n>-<name>/maintenance.tf`), never in a module's, since OpenTofu refuses `import` blocks
in a module. `moved` and `removed` blocks MAY be in either. Each `import` block SHALL come with
its description (requirement "Import blocks and descriptions come in pairs").

#### Scenario: An import in a stage's maintenance.tf is accepted
- **WHEN** `tofu/` is checked and `tofu/2-project-factory/maintenance.tf` holds a dated `import` block for `google_folder.audit` with `id = "folders/456"`, and `tofu/2-project-factory/imports/2026-12-14-audit-folder.json` describes it
- **THEN** the check passes

#### Scenario: An import in a module's maintenance.tf is refused
- **WHEN** `tofu/` is checked and `tofu/2-github/modules/labels/maintenance.tf` holds a dated `import` block on line 2
- **THEN** the check fails with a message that contains `tofu/2-github/modules/labels/maintenance.tf:2` and says `import` blocks belong in the stage's own directory

#### Scenario: A moved block in a module's maintenance.tf is accepted
- **WHEN** `tofu/` is checked and `tofu/2-github/modules/labels/maintenance.tf` holds a dated `moved` block
- **THEN** the check passes

### Requirement: A removed block forgets, never destroys
Each `removed` block SHALL say `lifecycle { destroy = false }`, so it takes the object out of
the state and leaves the object itself in place, and the plan shows no warning for it.

#### Scenario: A removed block that forgets is accepted
- **WHEN** `tofu/` is checked and a dated `removed` block in `tofu/2-project-factory/maintenance.tf` holds `lifecycle { destroy = false }`
- **THEN** the check passes

#### Scenario: A removed block without its lifecycle is refused
- **WHEN** `tofu/` is checked and a dated `removed` block on line 3 of `tofu/2-project-factory/maintenance.tf` has no `lifecycle` block
- **THEN** the check fails with a message that contains `tofu/2-project-factory/maintenance.tf:3` and `destroy = false`

#### Scenario: A removed block that destroys is refused
- **WHEN** `tofu/` is checked and a dated `removed` block says `lifecycle { destroy = true }`
- **THEN** the check fails with a message that names the file, the block's line and `destroy = false`

#### Scenario: A forgetting removed block plans with no lifecycle warning
- **WHEN** a configuration with one `terraform_data` resource is applied with OpenTofu, then the resource is taken out of the code and a `maintenance.tf` with a dated `removed` block for it, saying `lifecycle { destroy = false }`, is added, and the configuration is planned
- **THEN** the plan takes the resource out of the state and destroys nothing
- **AND** OpenTofu's output holds no `Missing lifecycle from the removed block` warning (its warning that the resource will be removed from the state is the expected notice of a forget)

### Requirement: ci takes the maintenance track only for a pull request that changes only maintenance.tf files
ci SHALL take the maintenance track for a pull request when at least one file changed between
the point where it left its base branch and its head, and every changed file is a
`maintenance.tf` under `tofu/` or a description (`tofu/<n>-<name>/imports/*.json`, spec
`stage-import`). Every other pull request and every push SHALL take the normal
track, which runs every check.

#### Scenario: A pull request that adds a block to a maintenance.tf
- **WHEN** ci runs for a pull request whose only change adds a dated `moved` block to `tofu/2-github/maintenance.tf`
- **THEN** it takes the maintenance track

#### Scenario: A pull request that adds a new maintenance.tf
- **WHEN** ci runs for a pull request whose only change adds `tofu/2-github/modules/labels/maintenance.tf` holding a dated `moved` block
- **THEN** it takes the maintenance track

#### Scenario: A pull request that adds an import block with its description
- **WHEN** ci runs for a pull request whose only changes add a dated `import` block to `tofu/2-project-factory/maintenance.tf` and add `tofu/2-project-factory/imports/2026-12-14-audit-folder.json`, its description
- **THEN** it takes the maintenance track

#### Scenario: A JSON file elsewhere is another file
- **WHEN** ci runs for a pull request that adds a dated `import` block to `tofu/2-project-factory/maintenance.tf` and adds `tofu/2-project-factory/audit-folder.json`
- **THEN** it takes the normal track

#### Scenario: A pull request that also changes another file
- **WHEN** ci runs for a pull request that adds a dated `moved` block to `tofu/2-github/maintenance.tf` and changes `config/github/labels.yaml`
- **THEN** it takes the normal track

#### Scenario: A maintenance.tf outside tofu/ is another file
- **WHEN** ci runs for a pull request whose only change adds `tests/behaviour/stages/2-github/maintenance.tf`
- **THEN** it takes the normal track

#### Scenario: A pull request that changes no file
- **WHEN** ci runs for a pull request whose head changes no file from where it left its base branch
- **THEN** it takes the normal track

#### Scenario: Changes on the base branch since the pull request left it don't count
- **WHEN** ci runs for a pull request whose only change adds a dated `moved` block to `tofu/2-github/maintenance.tf`, and the base branch has since gained a change to `go.mod`
- **THEN** it takes the maintenance track

#### Scenario: A file whose name git quotes is another file
- **WHEN** ci runs for a pull request that adds a dated `moved` block to `tofu/2-github/maintenance.tf` and adds `cmd/é.go`, a name git prints quoted (`"b/cmd/\303\251.go"`) in its diff
- **THEN** it takes the normal track

#### Scenario: A push takes the normal track
- **WHEN** ci runs for a push
- **THEN** it takes the normal track without calling git

### Requirement: A maintenance pull request only adds blocks
On the maintenance track ci SHALL fail, naming the file (and the line where there is one), when
the pull request removes or changes a line, deletes or renames a file, changes a file's mode, or
adds a line inside a
block already there, or when any `maintenance.tf` under `tofu/` breaks a rule of this spec or
can't be read by OpenTofu. When ci can't read git's comparison of a changed file, it SHALL
fail and take neither track.

#### Scenario: Added blocks pass
- **WHEN** ci runs for a maintenance pull request that adds a dated `moved` block to `tofu/2-github/maintenance.tf` and a dated `import` block to `tofu/2-project-factory/maintenance.tf` with its description, the new file `tofu/2-project-factory/imports/2026-12-14-audit-folder.json`
- **THEN** ci passes

#### Scenario: A removed line is refused
- **WHEN** ci runs for a maintenance pull request that adds a dated block to `tofu/2-github/maintenance.tf` and removes its line 5
- **THEN** ci fails with a message that contains `tofu/2-github/maintenance.tf:5` and says a maintenance pull request only adds

#### Scenario: A changed line is refused
- **WHEN** ci runs for a maintenance pull request that changes the `to` line (line 9) of a block already in `tofu/2-github/maintenance.tf`
- **THEN** ci fails with a message that contains `tofu/2-github/maintenance.tf:9` and says a maintenance pull request only adds

#### Scenario: A deleted maintenance.tf is refused
- **WHEN** ci runs for a maintenance pull request that deletes `tofu/2-project-factory/maintenance.tf`
- **THEN** ci fails with a message that names `tofu/2-project-factory/maintenance.tf` and says a maintenance pull request deletes no file

#### Scenario: A renamed maintenance.tf is refused
- **WHEN** ci runs for a maintenance pull request that moves `tofu/2-github/maintenance.tf` to `tofu/2-github/modules/labels/maintenance.tf`
- **THEN** ci fails with a message that names both files and says a maintenance pull request renames no file

#### Scenario: A changed file mode is refused
- **WHEN** ci runs for a maintenance pull request that adds a dated block to `tofu/2-github/maintenance.tf` and makes it executable (mode 100644 to 100755)
- **THEN** ci fails with a message that names `tofu/2-github/maintenance.tf` and says a maintenance pull request changes no file mode

#### Scenario: A line added inside a block already there is refused
- **WHEN** ci runs for a maintenance pull request that adds only a `lifecycle` line inside a `removed` block already in `tofu/2-project-factory/maintenance.tf`, on line 6, and again one that adds there, from line 6, lines that are themselves a whole dated `import` block
- **THEN** each run fails with a message that contains `tofu/2-project-factory/maintenance.tf:6` and says a maintenance pull request adds whole blocks

#### Scenario: A comparison ci can't read is refused
- **WHEN** ci runs for a pull request whose only change adds a dated `moved` block to `tofu/2-wé/maintenance.tf`, a name git prints quoted (`"a/tofu/2-w\303\251/maintenance.tf"`) in its diff
- **THEN** ci fails with a message that says it can't read git's comparison, and hands on no track

#### Scenario: An added block that breaks a rule is refused
- **WHEN** ci runs for a maintenance pull request that adds, on line 3 of `tofu/2-github/maintenance.tf`, a `moved` block with no dated comment
- **THEN** ci fails with a message that contains `tofu/2-github/maintenance.tf:3` and `# YYYY-MM-DD:`

#### Scenario: A maintenance.tf the pull request didn't touch is checked too
- **WHEN** ci runs for a maintenance pull request that adds a dated block to `tofu/2-github/maintenance.tf`, and `tofu/2-project-factory/maintenance.tf`, unchanged, holds an `import` block with no dated comment
- **THEN** ci fails with a message that names `tofu/2-project-factory/maintenance.tf` and the block's line

#### Scenario: An added import block without its description is refused
- **WHEN** ci runs for a maintenance pull request that adds only a dated `import` block for `google_folder.audit` to `tofu/2-project-factory/maintenance.tf`
- **THEN** ci fails with a message that names `tofu/2-project-factory/maintenance.tf`, the block's line and `google_folder.audit` and says it has no description

### Requirement: A maintenance pull request passes without the build and acceptance tests
On the maintenance track ci's job `ci` SHALL still run and report, and SHALL skip the heavy
steps; on the normal track it SHALL run them, and SHALL fail when there are no tests to run.
It SHALL run for every pull request, in the merge queue and for every push to `main`. The commits the track is decided from
SHALL reach the decision only through the environment.

#### Scenario: ci runs for every pull request and on main
- **WHEN** `.github/workflows/ci.yaml` is read as text
- **THEN** it runs on every pull request, in the merge queue and on a push to `main`, with no path filter, and its job `ci` has no condition

#### Scenario: The heavy steps run only on the normal track
- **WHEN** `.github/workflows/ci.yaml` is read as text
- **THEN** the track is decided by a step before the unit tests, the behaviour tests, the OpenSpec validation and actionlint
- **AND** each of those four steps runs only when the decision is not the maintenance track, and the decision's own step has no condition

#### Scenario: ci fails when it finds no tests
- **WHEN** ci's unit test step runs in a checkout with no Go package, and its behaviour test step in one with no `tests/`
- **THEN** each step fails

#### Scenario: The commits reach the decision only through the environment
- **WHEN** `.github/workflows/ci.yaml` is read as text
- **THEN** the step that decides the track takes the base and head commits from its `env:`, and its `run:` holds no `${{`

#### Scenario: A valid maintenance pull request passes without the heavy steps
- **WHEN** the track decision runs for a maintenance pull request that adds a dated `moved` block to `tofu/2-github/maintenance.tf`
- **THEN** it succeeds and hands on that the track is maintenance, and runs no `go`, `npx` or `actionlint`

#### Scenario: The normal track is handed on
- **WHEN** the track decision runs for a pull request that also changes `go.mod`
- **THEN** it succeeds and hands on that the track is normal

### Requirement: A maintenance pull request's run page lists the blocks it adds
On the maintenance track ci's run page SHALL say it is a maintenance pull request and list each
block the pull request adds: its file, its kind, its address (`to` for `import`, `from` and `to`
for `moved`, `from` for `removed`) and its dated comment line; and each description it adds: its
file, its `to` and its `id`, never its attributes.

#### Scenario: The added blocks are listed
- **WHEN** the track decision runs for a maintenance pull request that adds to `tofu/2-github/maintenance.tf` a `moved` block from `module.labels.github_label.this["tackler/tackler:smoke"]` to `module.labels.github_label.this["tackler/tackler:proof"]` under `# 2026-12-14: rename tackler:smoke`
- **THEN** the step summary says `maintenance pull request` and holds `tofu/2-github/maintenance.tf`, `moved`, both addresses and `2026-12-14: rename tackler:smoke`

#### Scenario: Blocks already there are not listed
- **WHEN** the track decision runs for a maintenance pull request that adds one block to a `maintenance.tf` already holding another
- **THEN** the step summary lists the added block only

#### Scenario: The added descriptions are listed
- **WHEN** the track decision runs for a maintenance pull request that adds a dated `import` block for `google_folder.audit` with `id = "folders/456"` to `tofu/2-project-factory/maintenance.tf` and its description `tofu/2-project-factory/imports/2026-12-14-audit-folder.json`, whose attributes hold `described-value-x`
- **THEN** the step summary lists the block and the description's file with `google_folder.audit` and `folders/456`
- **AND** `described-value-x` appears nowhere in the step summary, stdout or stderr

### Requirement: ci's track decision shows git's and OpenTofu's own errors
When git or OpenTofu fails during the track decision, ci SHALL fail with a message that holds
the program's own error (spec `upstream-errors`), never its standard output, and SHALL take
neither track.

#### Scenario: git can't read the base commit
- **WHEN** the track decision runs for a pull request and git fails comparing the commits, printing `fatal: bad object 1111111111111111111111111111111111111111` on standard error
- **THEN** it fails with an `::error::` line that holds git's message, and hands on no track

#### Scenario: OpenTofu can't read a maintenance.tf
- **WHEN** the track decision runs for a maintenance pull request whose `tofu/2-github/maintenance.tf` has a block with no closing brace, and OpenTofu prints `Unclosed configuration block` on standard error
- **THEN** it fails with an `::error::` line that holds OpenTofu's message and names `tofu/2-github/maintenance.tf`

### Requirement: Descriptions live only in a stage's imports directory
Every description SHALL be a file `tofu/<n>-<name>/imports/<YYYY-MM-DD>-<name>.json` of a stage
directory, with a real calendar date and a name of lower-case letters, digits and dashes, in the
form spec `stage-import` gives: a JSON object with exactly `to`, `id`, `provider`,
`schema_version` and `attributes`. Any other file under an `imports/` directory of `tofu/`
SHALL be refused, named by file.

#### Scenario: A description in its place is accepted
- **WHEN** `tofu/` is checked and `tofu/2-project-factory/imports/2026-12-14-audit-folder.json` describes `google_folder.audit` with `id` `folders/456`, and `tofu/2-project-factory/maintenance.tf` holds its dated `import` block
- **THEN** the check passes

#### Scenario: A description in the wrong place or with the wrong name is refused
- **WHEN** `tofu/` is checked with that description instead at `tofu/2-github/modules/labels/imports/2026-12-14-audit-folder.json`, again at `tofu/2-project-factory/imports/audit-folder.json`, again at `tofu/2-project-factory/imports/2026-02-30-audit-folder.json`, and again at `tofu/2-project-factory/imports/2026-12-14-audit-folder.yaml`
- **THEN** each check fails with a message that names the file

#### Scenario: A description not in the form is refused
- **WHEN** `tofu/` is checked and `tofu/2-project-factory/imports/2026-12-14-audit-folder.json` holds something that is not JSON, again an object without `provider`, again one with an extra key `notes`, and again one whose `to` is not one literal resource address
- **THEN** each check fails with a message that names the file

### Requirement: Import blocks and descriptions come in pairs
Each `import` block SHALL have exactly one description in its stage's `imports/` directory with
the block's `to` and, as a literal string, its `id`; each description SHALL have exactly one
`import` block in its stage's `maintenance.tf` with its `to`. A violation SHALL be named by file
(and line for a block) and address.

#### Scenario: An import block without a description
- **WHEN** `tofu/` is checked and the dated `import` block for `google_folder.audit` on line 3 of `tofu/2-project-factory/maintenance.tf` has no description
- **THEN** the check fails with a message that contains `tofu/2-project-factory/maintenance.tf:3`, `google_folder.audit` and `description`

#### Scenario: A description without an import block
- **WHEN** `tofu/` is checked and `tofu/2-project-factory/imports/2026-12-14-audit-folder.json` describes `google_folder.audit` but no `import` block names it, and again when the only block for it is in `tofu/2-github/maintenance.tf`
- **THEN** each check fails with a message that names the description's file and `google_folder.audit`

#### Scenario: A description with another ID
- **WHEN** `tofu/` is checked and the description of `google_folder.audit` has `id` `folders/789` while its block has `id = "folders/456"`, and again the block's `id` is `var.audit_id`
- **THEN** each check fails with a message that names the description's file, the block's file and line and `id`

#### Scenario: Two descriptions of one object
- **WHEN** `tofu/` is checked and both `tofu/2-project-factory/imports/2026-12-14-audit-folder.json` and `tofu/2-project-factory/imports/2026-12-15-audit.json` describe `google_folder.audit`
- **THEN** the check fails with a message that names both files and `google_folder.audit`

### Requirement: A maintenance pull request adds descriptions only as new files
On the maintenance track ci SHALL fail, naming the file, when the pull request changes a
description already there, and when any description under `tofu/` breaks a rule of this spec.

#### Scenario: A changed description is refused
- **WHEN** ci runs for a maintenance pull request that adds a dated `import` block to `tofu/2-project-factory/maintenance.tf` and changes `tofu/2-project-factory/imports/2026-12-14-audit-folder.json`, a description already there
- **THEN** ci fails with a message that names that file and says a maintenance pull request only adds new descriptions

#### Scenario: An added description that breaks a rule is refused
- **WHEN** ci runs for a maintenance pull request that adds a dated `import` block for `google_folder.audit` to `tofu/2-project-factory/maintenance.tf` and `tofu/2-project-factory/imports/2026-12-14-audit-folder.json`, which holds an extra key `notes`
- **THEN** ci fails with a message that names `tofu/2-project-factory/imports/2026-12-14-audit-folder.json`
