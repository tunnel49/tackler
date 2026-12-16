# Tasks

## 1. Record the plans before the move (stage-code)

- [x] 1.1 Record, from the code and configuration as they are, each stage's plan with its test inputs and the repository's configuration (stage 0 also limited to `bootstrap.targets`): addresses and configured values, as fixtures under `tests/behaviour/stages/<stage>/`; verify the recording test passes against today's code

## 2. Stage 0 reads `config/gcp/org-setup/` (organization-baseline, stage-access, stage-code, bootstrap-targets)

- [x] 2.1 The harness gives a scenario its own `org-setup` dataset directory in place of the copy's (replaces `<scenario>.org.yaml`); move the `0-bootstrap/*.org.yaml` fixtures and the helper modules `set-logs-project` and `set-policies` to the new files
- [x] 2.2 Scenario "Configured roles reach the read-write identities"
- [x] 2.3 Scenario "A role for a read-only identity is refused"
- [x] 2.4 Scenario "A role for an unknown identity is refused"
- [x] 2.5 Scenario "The repository's configuration gives no read-only identity a role"
- [x] 2.6 Scenario "A read-only identity holds no role on a project, folder, the organization or billing"
- [x] 2.7 Scenario "The bootstrap read-write identity holds the baseline's roles"
- [x] 2.8 Scenario "No read-only identity gains access through the baseline"
- [x] 2.9 Scenario "The bootstrap read-write identity manages Artifact Registry"
- [x] 2.10 Scenario "Nothing new for Plan"
- [x] 2.11 Scenario "The workloads read-write identity manages Cloud Run"
- [x] 2.12 Scenario "Approved Apply runs act as the read-write identities and find the keys" (bootstrap set)
- [x] 2.13 Scenario "The bootstrap read-write identity gets its configured roles" (bootstrap set)
- [x] 2.14 Scenario "Configured group roles are granted to the group"
- [x] 2.15 Scenario "Main's groups keep their roles"
- [x] 2.16 Scenario "A role for a person is refused"
- [x] 2.17 Scenario "An entry without a member type is refused"
- [x] 2.18 Scenario "A group outside the organization and the billing account is refused" (both cases)
- [x] 2.19 Scenario "Main's rules are in force"
- [x] 2.20 Scenario "A service account is used only in its own project"
- [x] 2.21 Scenario "A rule taken out is lifted"
- [x] 2.22 Scenario "A deny rule is refused"
- [x] 2.23 Scenario "A conditional rule is refused"
- [x] 2.24 Scenario "A constraint in two files is refused"
- [x] 2.25 Scenario "The logs project is planned in foundation"
- [x] 2.26 Scenario "The audit bucket keeps logs for the configured days"
- [x] 2.27 Scenario "The logs project's ID is kept" (the display name changed in `log-0.yaml`)
- [x] 2.28 Scenario "The alert address gets main's kinds of mail"
- [x] 2.29 Scenario "An address in the configuration is refused"
- [x] 2.30 Scenario "A run counts as approved only when the approver started its first attempt" (the approver from `defaults.yaml`)
- [x] 2.31 Scenario "The baseline's objects have main's names"
- [x] 2.32 Scenario "Another name for the units folder is refused"
- [x] 2.33 Scenario "A FAST key Tackler doesn't apply is refused"
- [x] 2.34 Scenario "A FAST file Tackler doesn't read is refused"
- [x] 2.35 Scenario "Stage 0 plans what it planned before the move"
- [x] 2.36 Scenario "The bootstrap set is the same"
- [x] 2.37 The stage's own tests (`tofu/0-bootstrap/tests/`) and the new-organization run's copy (`internal/bootstrap/neworg_test.go`) use the new files

## 3. Stage 1 reads `config/gcp/project-factory/folders/` (unit-folders)

- [x] 3.1 The harness gives a scenario its own `project-factory` dataset directory (replaces `<scenario>.units.yaml`); move `weave-and-lab.units.yaml` and the helper module `take-lab-out` to unit folder files
- [x] 3.2 Scenario "Each unit gets a folder inside units"
- [x] 3.3 Scenario "Main's unit stays"
- [x] 3.4 Scenario "A unit taken out of the configuration" (a unit's directory removed)
- [x] 3.5 Scenario "A unit file with another name is refused"
- [x] 3.6 Scenario "A unit file with another parent is refused"
- [x] 3.7 Scenario "A folder inside a unit is refused"
- [x] 3.8 Scenario "Stage 1 plans what it planned before the move"

## 4. Stage 2 reads `config/gcp/project-factory/projects/` and the approver (unit-projects, signin-service, github-labels)

- [x] 4.1 Move stage 2's `*.units.yaml` fixtures and the helper module `set-units` to project files
- [x] 4.2 Scenario "Each listed project is planned in its unit's folder"
- [x] 4.3 Scenario "Main's unit lists no project"
- [x] 4.4 Scenario "A project without a data class is refused"
- [x] 4.5 Scenario "A class outside the allowed values is refused"
- [x] 4.6 Scenario "Another label is refused"
- [x] 4.7 Scenario "A name that doesn't fit is refused"
- [x] 4.8 Scenario "A display name of 30 characters is accepted"
- [x] 4.9 Scenario "A changed class changes the labels in place" and "The ID is kept" (the label changed in the project file)
- [x] 4.10 Scenarios "A project taken out of the configuration", "A rename with its moved block keeps the project" and "A rename without its moved block fails" (a project file removed or renamed)
- [x] 4.11 Scenario "A unit not yet handed on is named"
- [x] 4.12 Scenario "A project key Tackler doesn't apply is refused"
- [x] 4.13 Scenario "The service's settings" (the approver from `defaults.yaml`)
- [x] 4.14 Scenario "Stage 2 is planned with Tackler's provider and no network"
- [x] 4.15 Scenario "Stage 2 plans what it planned before the move"
- [x] 4.16 Scenario "Repository settings are planned with no request to GitHub" and "Stage 2 is planned with Tackler's provider and no network" (deltas rebased on main's text after main was merged in: the `repos` module, `config/github/repos.yaml`, `config/gcp/`)
- [x] 4.17 Scenario "A unit with no project not yet handed on is named" (units from `folders/`, not from `projects/`; stage 2's datasets gain the test units' folders)
- [x] 4.18 Scenario "Projects of a unit the configuration doesn't list are refused"

## 5. The old files go (stage-code)

- [x] 5.1 Remove `config/gcp/org.yaml` and `config/gcp/units.yaml`; Scenario "The old configuration file is refused"
- [x] 5.2 Scenario "The repository's configuration is read whole"; `go test ./...` and `openspec validate --all --strict` pass
- [x] 5.3 Scenario "A dataset file that isn't a YAML mapping is refused" (stage 0: not YAML, a list)
- [x] 5.4 Scenario "A dataset file that isn't a YAML mapping is refused" (stage 1)
- [x] 5.5 Scenario "A dataset file that isn't a YAML mapping is refused" (stage 2)
- [x] 5.6 Scenario "A file stage 2 doesn't read is refused" (a file directly in `projects/`, a `.yml`, a file deeper than `projects/<unit>/`)

## 6. Documentation

- [x] 6.1 Update `CLAUDE.md` (layout: `config/gcp/org-setup/` and `config/gcp/project-factory/`; the stage code and harness notes that name `org.yaml`/`units.yaml`), `docs/design.md` (Access, organization baseline, stages 1 and 2, the harness), `docs/bootstrap.md`, `docs/owner-review.md`, and `docs/fast.md` (the configuration row leaves "still to follow"; kept differences: the two datasets' place and names, `tackler:` in `defaults.yaml`, `iam_by_principals` additive everywhere, classes as labels, the unit as the project's directory, settings not in `defaults.yaml`, no schema validation); the Purpose paragraphs of the `organization-baseline`, `unit-folders` and `unit-projects` specs that name the old files; verify no file outside `openspec/changes/archive/` names `config/gcp/org.yaml` or `units.yaml` but the refusal's own test
