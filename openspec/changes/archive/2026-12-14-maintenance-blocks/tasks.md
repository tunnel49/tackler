# Tasks

## 1. Test list: the rules (spec state-maintenance)

- [x] 1.1 Scenario "Maintenance blocks, comments and blank lines are accepted"
- [x] 1.2 Scenario "A resource in a maintenance.tf is refused"
- [x] 1.3 Scenario "Any other block in a maintenance.tf is refused": `locals`, `variable`, `output`, `data`, `module`
- [x] 1.3a Requirement "A maintenance.tf holds only maintenance blocks", a case found in the loop: a line outside any block (an attribute `x = 1`) is refused
- [x] 1.4 Scenario "A dated block is accepted"
- [x] 1.5 Scenario "A block without a comment is refused": blank line above; block on the first line
- [x] 1.6 Scenario "A comment without a date is refused"
- [x] 1.7 Scenario "An impossible date is refused": `2026-02-30`, `2026-13-01`
- [x] 1.8 Scenario "A date without a reason is refused"
- [x] 1.9 Scenario "More comment lines after the dated line are accepted"
- [x] 1.10 Scenario "A moved block in another file is refused"
- Moot (verify suggestion S4, a `moved` block whose `{` is on the next line, in another `.tf`): OpenTofu 1.13.11 refuses such a header (`Argument or block definition required`), so the file fails the stage tests on the normal track and `tofu fmt` on the maintenance track; the scanner is left as it is.
- [x] 1.11 Scenario "An import or removed block in another file is refused": `import`, `removed`
- [x] 1.12 Scenario "A commented-out block is not a block"
- [x] 1.13 Scenario "A maintenance.tf outside a stage's code is refused": `tofu/maintenance.tf`, `tofu/0-bootstrap/tests/maintenance.tf`
- [x] 1.14 Scenario "An import in a stage's maintenance.tf is accepted"
- [x] 1.15 Scenario "An import in a module's maintenance.tf is refused"
- [x] 1.16 Scenario "A moved block in a module's maintenance.tf is accepted"
- [x] 1.17 Scenario "A removed block that forgets is accepted"
- [x] 1.18 Scenario "A removed block without its lifecycle is refused"
- [x] 1.19 Scenario "A removed block that destroys is refused"
- [x] 1.20 Scenario "The repository's stage code meets the rules": the stage text check in `tests/behaviour/stages/` runs the rules on the repository; migration: `tofu/2-workloads/moved.tf` renamed to `maintenance.tf`, its guidance updated (dated blocks, maintenance pull requests only add)
- [x] 1.21 Scenario "A forgetting removed block plans with no lifecycle warning" (real tofu, `terraform_data`, no provider download)

## 2. Test list: the track decision (spec state-maintenance)

- [x] 2.1 Scenario "A push takes the normal track" (git never called)
- [x] 2.2 Scenario "A pull request that adds a block to a maintenance.tf"
- [x] 2.3 Scenario "The normal track is handed on"
- [x] 2.4 Scenario "A pull request that also changes another file"
- [x] 2.5 Scenario "A maintenance.tf outside tofu/ is another file"
- [x] 2.6 Scenario "A pull request that adds a new maintenance.tf"
- [x] 2.7 Scenario "A pull request that changes no file"
- [x] 2.8 Scenario "Changes on the base branch since the pull request left it don't count"
- [x] 2.9 Scenario "git can't read the base commit"
- [x] 2.10 Scenario "A file whose name git quotes is another file" (verify finding: the changed files are listed by git's NUL-separated raw listing, never quoted, not read from the patch's headers)

## 3. Test list: the maintenance track's checks (spec state-maintenance)

- [x] 3.1 Scenario "Added blocks pass"
- [x] 3.2 Scenario "A removed line is refused"
- [x] 3.3 Scenario "A changed line is refused"
- [x] 3.4 Scenario "A deleted maintenance.tf is refused"
- [x] 3.5 Scenario "A renamed maintenance.tf is refused"
- [x] 3.5a Scenario "A changed file mode is refused" (verify finding: a chmod of a maintenance.tf took the maintenance track and passed)
- [x] 3.6 Scenario "A line added inside a block already there is refused"
- [x] 3.6a Scenario "A line added inside a block already there is refused": a whole dated `import` block added inside a `removed` block already there (verify finding: each run of added lines must start and end outside any block of the head's file)
- [x] 3.7 Scenario "An added block that breaks a rule is refused"
- [x] 3.8 Scenario "A maintenance.tf the pull request didn't touch is checked too"
- [x] 3.9 Scenario "OpenTofu can't read a maintenance.tf"
- [x] 3.10 Scenario "A valid maintenance pull request passes without the heavy steps"
- [x] 3.11 Scenario "The added blocks are listed"
- [x] 3.12 Scenario "Blocks already there are not listed"
- [x] 3.13 Scenario "A comparison ci can't read is refused" (verify finding: a `diff --git` header that isn't `a/<path> b/<path>` for a listed file fails closed)

## 4. Test list: ci.yaml (spec state-maintenance, workflow text tests)

- [x] 4.1 Scenario "ci runs for every pull request"
- [x] 4.2 Scenario "The heavy steps run only on the normal track": the decision step before the four, each of the four conditioned on it, the decision step unconditioned
- [x] 4.3 Scenario "The commits reach the decision only through the environment" (and the checkout makes the merge base available, design.md Decision 3)

## 5. Documentation

- [x] 5.1 CLAUDE.md: layout (`maintenance` for `moved` in `tofu/2-workloads/`, the new command and package), Rules (maintenance blocks only in dated `maintenance.tf`, `import` only in a stage directory, `removed` forgets, ci's two tracks); `config/github/labels.yaml`'s rename note names `tofu/2-workloads/maintenance.tf`
- [x] 5.2 docs/design.md: state maintenance as code and ci's maintenance track
- [x] 5.3 docs/bootstrap.md: a short "Maintain the state" section: how to write a maintenance pull request (only `maintenance.tf` files, only added dated blocks, prep work in an earlier normal pull request, `removed` with `destroy = false`, `import` still refused by Plan until its change)
- [x] 5.4 docs/owner-review.md, a section "Change maintenance-blocks": the dated comment is the first line of the comment run above a block (more lines may follow); a line added inside a block already there is refused; the maintenance track has OpenTofu read each `maintenance.tf` (syntax, not formatting) and checks every `maintenance.tf`, not only the changed ones; a pull request that changes no file, or only removes blocks, fails or takes the normal track as the spec says (cleanup deferred); a `removed` block can't name one instance of a `for_each` (OpenTofu refuses keys); spec `stage-plan` left as it is (Plan refuses an adoption wherever the `import` is)
- [x] 5.5 `openspec validate --all --strict` and `go test ./...` pass
