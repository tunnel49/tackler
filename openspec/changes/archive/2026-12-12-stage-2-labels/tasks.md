## 1. Stage 2's labels (test list, in order)

Harness note: stage 2 requires `tunnel49.local/tackler/github`, and `mock_provider "github"`
(with `alias = "labels"`, the local name the stage requires it under) takes its schema from the
installed provider, so `tofu init` must install it (checked with tofu 1.13: without it, `tofu
test` fails "Missing required provider"). `tests/behaviour/stages/` builds the provider once per
`go test` run (`clitest.Build("./cmd/terraform-provider-github")`) into an unpacked mirror, as
`tests/behaviour/github-provider/` does, and `initStage` gives a stage whose code requires it a
CLI configuration (`TF_CLI_CONFIG_FILE`) that installs `tunnel49.local/*/*` from it (a pattern
needs both parts) and everything else directly; the mirror goes in `TestMain`'s cleanup.
Assertions read the labels through the module's output `labels` (a test can't reach a child
module's resources). The committed lock pins the provider's version only, with no hashes: a hash
is of one build (it changes with the code, the Go toolchain or the checkout path), so a
committed one would fail `tofu init` elsewhere; `tofu init` records the hash of the build at
hand, which the sealed plan carries into Apply. The state text check reads only the stage's own
files, not `modules/` (a module's `terraform` block came first).

- [x] 1.1 github-labels, Scenario "Main's smoke label stays" (first stage 2 code: versions with backend and encryption as stage 1, `owner` and ephemeral `token_labels`, the labels provider configuration, the labels module; `config/github/labels.yaml` from main; the harness learns the mirror; lock file committed)
- [x] 1.2 github-labels, Scenario "Each configured label is planned" (a scenario's own labels file, as `units` replaces `units.yaml`; passed with 1.1's module, no code needed)
- [x] 1.3 github-labels, Scenario "A label without a description gets an empty one" (passed with 1.1's module: its `optional(string, "")` default)
- [x] 1.4 github-labels, Scenario "A new colour updates the label in place" (passed with 1.1's module; the helper module `set-labels/` rewrites the copy's `labels.yaml` between runs; the harness's `planRun` reads one run's plan from `tofu test -verbose`, since an assertion can't see actions; the stage's runs pin the label IDs, as the stand-in plans a new made-up ID at every plan)
- [x] 1.5 github-labels, Scenario "A label taken out is deleted, the others kept" (passed with 1.1's module; as 1.4, with `set-labels/` and `planRun`)
- [x] 1.6 github-labels, Scenario "A rename with its note renames in place" (passed with 1.1's module; not under `tofu test`, which reads the code once and refuses a `moved` block whose old entry is still configured: the harness's `liveStage` runs plain tofu on a copy with Tackler's provider, the fake GitHub API and a local backend, and `plant`s the scenario's labels and `moved` file between the apply and the plan, read with `tofu show -json`)
- [x] 1.7 github-labels, Scenario "The configuration says how to rename" (text check of `labels.yaml`'s comments; the file they name, `tofu/2-workloads/moved.tf`, holds the commented example, as main's; the rename scenario's `plant` replaces it in its copy)
- [x] 1.8 stage-code, Scenario "Stage 2 has no data source" (passed at once; stage 0's text check became `noLiveDataSource(stage)`, modules included)
- [x] 1.9 stage-plan, Scenario "Only the stage's own state is read" for stage 2: `2-workloads` joins the stage list of `state_test.go` (backend prefix, enforced encryption; passed at once with 1.1's `versions.tf`)
- [x] 1.10 github-labels, Scenario "Stage 2 is planned with Tackler's provider and no network" (passed at once with 1.1's code, on the harness's `liveStage`: real provider from the mirror, `tofu plan -refresh=false` on a local backend, fake GitHub API records no request)

## 2. One credential per module

- [x] 2.1 stage-code, Scenario "The labels module holds only the labels credential" (passed at once with 1.1's code; text check in `code_test.go` with `hclBlocks`, `githubConfigs` and `attr` for module, provider and variable blocks)
- [x] 2.2 stage-code, Scenario "Stage 2 has no default GitHub provider configuration" (passed at once with 1.1's code; text check, modules included)
- [x] 2.3 stage-code, Scenario "Code that would borrow a credential fails the check" (one case per planted violation on a copy of `tofu/`, as the authoritative-IAM check does, plus the unchanged copy passing; the check is `borrowedCredentials` in `code_test.go`: a module holding GitHub resources is given exactly `github.<module>`, whose token is `var.token_<module>`)
- [x] 2.4 stage-code, Scenario "The labels token is ephemeral" (passed at once with 1.1's `variables.tf`; text check of every `token_*` variable, modules included)

## 3. Owner and provider for Plan

- [x] 3.1 stage-plan, Scenario "Stage 2 gets the owner's login" (the `owner` row in `internal/stage`'s settings table; behaviour test in `tests/behaviour/stage/settings_test.go`, as the other settings scenarios)
- [x] 3.2 stage-plan, Scenario "Stage 0 gets its settings" still passes with the new row (stage 0 declares every input but `owner`; passed at once, shown failing when `owner` was required undeclared; `tableInputs` is the table but `owner`)
- [x] 3.2a stage-plan, Scenario "A stage gets only the settings it declares" for `owner` (discovered: the test checked the absence of `tableInputs` only, which left `owner` out; now the runner's `GITHUB_REPOSITORY_OWNER` is set and `owner` checked too; passed at once, shown failing with `owner` passed undeclared)
- [x] 3.3 plan-run, Scenario "The workflow passes the settings the bootstrap printed" (no `GITHUB_REPOSITORY_OWNER` in plan.yaml; passed at once, shown failing with it planted as an `env:` key and as a `$GITHUB_ENV` line; apply.yaml sets none of the three either, so Apply gets the runner's owner)
- [x] 3.4 plan-run, Scenario "Stage 2 is initialised with the built provider and nothing fetched" (the build tool, standard library only; packed mirror, design.md Decision 1: `cmd/build-provider`, logic in `internal/providerbuild`; behaviour test in `tests/behaviour/build-provider/` with real Go and tofu; the version's one source is `tofu/2-workloads/versions.tf`, read by the tool and both harnesses through `providerbuild.Version`)
- [x] 3.4a plan-run, under Scenario "Stage 2 is initialised with the built provider and nothing fetched": two builds of the provider from the same commit produce identical bytes, binary and zip (discovered: Plan's `tofu init` records the build's hash and Apply rebuilds; red with the VCS stamp once an untracked file appeared in the workspace between the builds; `go build -trimpath -buildvcs=false`; the build harness puts `git` on the build's PATH, as on the runner)
- [x] 3.5 plan-run, Scenario "The workflow builds the provider before signing in" (plan.yaml step `go run ./cmd/build-provider` between install-toolchain and auth; the existing plan.yaml scenarios still hold)
- [x] 3.6 stage-apply, Scenario "Apply installs Tackler's provider from the checked-out code" (discovered: Apply's `tofu init` of stage 2 fails without the build; apply.yaml step right after install-toolchain, as 3.5's; 3.5's check became `buildsTheProviderBeforeSigningIn(t, workflow)`, which lets Apply fetch artifact `plan`; "Apply's steps run in order" now leaves that step out; the existing apply.yaml scenarios still hold)

## 4. Rename in stage-apply

- [x] 4.1 stage-apply, Scenario "Nothing set when Apply starts widens write access": `module.labels.github_issue_label.bug` becomes `module.labels.github_label.bug` in `internal/stage/apply2_test.go` and `tests/behaviour/stage/credentials_test.go` (passed at once, no code change)

## 5. Whole suite and documentation

- [x] 5.1 Whole suite green: `go test -count=1 ./...` with `tofu` on PATH, `openspec validate --all --strict` (ci.yaml needs no change: install-toolchain puts Go and tofu on PATH before `go test ./tests/...`, which runs the build-provider and stages tests; the runner has `git` and `cp`; the stage 2 harness gives tofu its own CLI configuration)
- [x] 5.2 Update `docs/design.md` (stage 2, the labels module, the provider build for Plan, `owner`), `CLAUDE.md` (layout: `tofu/2-workloads/`, `config/github/labels.yaml`, the build tool, the settings list, the stage harness's mirror), `docs/owner-review.md` (build before sign-in; owner as a setting; A9 still open; no `imports.tf`); check by reading them against the specs (owner-review also: the lock without hashes, Apply rebuilding identically, existing labels not adopted)

## Workflow follow-up

- At archive, also rename `module.labels.github_issue_label.bug` to `module.labels.github_label.bug` in `openspec/specs/stage-apply/spec.md`'s conventions paragraph ("a valid stage 2 apply"), which a delta can't carry.
