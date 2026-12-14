## 1. Provider: `github_repository_settings` (tests in `tests/behaviour/github-provider/`)

- [x] 1.1 github-provider, Scenario "The provider offers labels and repository settings only"
- [x] 1.2 github-provider, Scenario "The setting is set on the existing repository"
- [x] 1.3 github-provider, Scenario "Matching repository settings are left as they are"
- [x] 1.4 github-provider, Scenario "A setting changed outside Tackler is set back"
- [x] 1.5 github-provider, Scenario "Planning repository settings from the state alone makes no request"
- [x] 1.6 github-provider, Scenario "A missing repository is not created"
- [x] 1.7 github-provider, Scenario "A hidden repository fails the apply"
- [x] 1.8a github-provider, Scenario "Settings GitHub doesn't show are kept as recorded"
- [x] 1.8 github-provider, Scenario "A hidden repository fails the settings' read"
- [x] 1.9 github-provider, Scenario "Repository settings taken out are only forgotten"
- [x] 1.10 github-provider, Scenario "A new repository replaces the settings"
- [x] 1.11 github-provider, Scenario "A refused token for repository settings"
- [x] 1.12 github-provider, Scenario "A missing permission for repository settings"
- [x] 1.13 github-provider, Scenario "An import of repository settings fails"
- [x] 1.14 github-provider, Scenario "No write replaces a whole object" still holds with the settings scenarios
- [x] 1.15 github-provider, Scenario "OpenTofu installs the provider from a local directory" still passes

## 2. Stage 2: repository settings (tests in `tests/behaviour/stages/`)

- [x] 2.1 github-repo-settings, Scenario "Every repository deletes merged branches"
- [x] 2.2 github-repo-settings, Scenario "Each configured repository's settings are planned"
- [x] 2.3 stage-code, Scenario "The repos module holds only the repos credential"
- [x] 2.4 stage-code, Scenarios "Stage 2 has no default GitHub provider configuration", "Code that would borrow a credential fails the check" and "The labels token is ephemeral" still pass with the repos module
- [x] 2.5 github-repo-settings, Scenario "A turned-off setting updates in place"
- [x] 2.6 github-repo-settings, Scenario "A repository taken out is destroyed in the plan, the others kept"
- [x] 2.7 github-repo-settings, Scenario "A repository taken out is left untouched on GitHub"
- [x] 2.8 github-repo-settings, Scenario "Repository settings are planned with no request to GitHub"
- [x] 2.9 github-labels, Scenario "Stage 2 is planned with Tackler's provider and no network"
- [x] 2.10 Whole suite green: `go test ./...` (with `tofu` on PATH), `openspec validate --all --strict`

## 3. Documentation

- [x] 3.1 Update `CLAUDE.md` (layout: `config/github/repos.yaml`, `modules/repos`; commands: the provider's `github_repository_settings`; the fake's repository settings), `docs/design.md` (the provider's second resource, stage 2's repos module), and the stage 2 description; check by reading them against the specs
