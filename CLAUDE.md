# tackler (spec-first rebuild)

tunnel49's setup as code: the Google Cloud organization and GitHub, managed with
OpenTofu and Tackler's own GitHub provider. This branch rebuilds it from specs; `main` keeps the
old implementation, which still owns the live state until the cut-over.

## How work is done: OpenSpec, then TDD

- Behaviour is defined in `openspec/specs/`, the only source of truth. Work goes through
  OpenSpec changes in `openspec/changes/`, using the OpenSpec skills in `.claude/skills/`:
  `openspec-explore` to think a change through, `openspec-propose` for proposal, specs, design
  and tasks, `openspec-apply-change` to implement it, `openspec-verify-change` to check the code against
  the change's specs, design and tasks, then `openspec-archive-change` when it's done (merges its
  specs into `openspec/specs/`). Don't change behaviour outside a change.
- Changes are suggested from `main`'s specs (by comparing them with this branch's
  `openspec/specs/`, without reading this branch's code). Turn each suggestion into a change here.
- Apply is Canon TDD, as written in `openspec/config.yaml` (`operations.apply.guidance`): the
  behaviour is known in advance (the proposal and spec scenarios); only the implementation design
  emerges through TDD (design.md only for a real choice). tasks.md is the test list, from the
  scenarios. One item at a time: one failing test, the least code to pass, refactor,
  commit; the list changes as the design emerges. At most one test drafted ahead. Every test
  names the spec scenario it covers.
- OpenSpec CLI: `npx -y @fission-ai/openspec@2.3.0 <command>` (Node 22.20 or later). Set
  `OPENSPEC_TELEMETRY=0` outside CI. `openspec validate --all --strict` before a PR (ci runs it too).
  The skills are generated: to regenerate them, set `profile custom` and workflows `propose,
  explore, apply, update, sync, archive, verify` with `openspec config set`, then run
  `OPENSPEC_SKILLS_SCOPE=project openspec update`.

## Layout (kept from main; created as changes need it)

```
.github/workflows/   ci.yaml, plan.yaml, apply.yaml, drift.yaml, app-import.yaml,
                     sweep-branches.yaml, pr-title.yaml (loom's check of a pull request's title
                     and description; .github/pull_request_template.md has its headings)
.github/actions/     install-toolchain, require-operator, mint-app-token, mint-read-only-tokens,
                     fetch-gandi-token, revoke-app-tokens
config/              what to manage, as data: github/ (repos.yaml (exists), labels.yaml (exists),
                     projects.yaml (exists), rulesets.yaml (exists),
                     apps/<module>.json),
                     gcp/ (org-setup/: stage 0's configuration as FAST's dataset files:
                     cicd.yaml (approver_github_id), organization/.config.yaml (contacts,
                     groups, stages), organization/org-policies/<service>.yaml (the
                     organization policies), projects/core/iac-0.yaml (the seed project's
                     stages), projects/core/log-0.yaml (the logs project), folders/units/
                     .config.yaml, billing-accounts/default.yaml (groups, stages); stages:
                     the read-write identities' roles, groups: the groups' roles; project-factory/: the units in FAST's
                     project-factory dataset, folders/<unit>/.config.yaml a unit (its folder,
                     made by stage 0), folders/<unit>/<name>.yaml one of its projects with its keys and GitHub
                     identities (stage 2-project-factory; weave/loom.yaml: Loom's sandbox key))
tofu/<n>-<name>/     one directory per stage: 0-org-setup, 2-project-factory (the
                     unit projects), 2-github (modules/ inside;
                     imports/<YYYY-MM-DD>-<name>.json: descriptions of objects to import, made
                     as a pull request needs them);
                     tofu/0-org-setup/ exists (versions, variables, locals, seed
                     (with the seed project's APIs, the sign-in service's image repository
                     and account), organization (folder units, a folder per
                     unit inside it, and their IDs handed on to 2-project-factory as
                     tfvars/0-org-setup.auto.tfvars.json in iac-outputs; the organization
                     baseline: folder foundation, the groups' roles, org policies, the logs
                     project with random kept ID, audit bucket and sink, billing_export
                     dataset, essential contacts), access,
                     checks .tf; tests/ for its own
                     mechanics; lock file committed); stage 1, 1-resman, folded into
                     stage 0 (tackler#175: its state and key stay until
                     tackler#176); tofu/2-project-factory/
                     exists (versions, variables, main (reads tfvars/0-org-setup.auto.tfvars.json
                     in iac-outputs),
                     maintenance .tf; modules/unit, modules/project; lock file committed);
                     tofu/2-github/ exists (versions, variables, providers (github one per
                     module, no default), main, maintenance, signin (the Cloud Run service)
                     .tf; modules/labels, modules/repos, modules/planning; lock file
                     committed: Tackler's provider version only, no hashes; google and random
                     with the OpenTofu registry's hashes; no DNS until tackler#101 brings it
                     back in Cloud DNS)
cmd/<command>/       Go commands, thin; logic in internal/
internal/            the logic, plus internal/testsupport/ (shared fakes and helpers)
tests/behaviour/<command>/  behaviour tests that call the command's API in-process
                            (gcp-bootstrap/: the new-organization run against a fixture clone and a served
                            stand-in release)
tests/behaviour/workflows/  workflow tests that read the workflow files as text
tests/behaviour/ci-track/   ci's track decision with fake git and tofu
tests/behaviour/github-provider/  the provider served in-process, real tofu against the
                            fake GitHub API (install_test.go: built into a mirror)
tests/behaviour/build-provider/  the build for Plan and Apply with real Go and tofu
tests/behaviour/build-signin-image/  the sign-in image's build with real Go and a stand-in
                            registry serving the base
tests/behaviour/object-writes/  text checks: no whole-policy call, no `PUT` but the image push's
tests/behaviour/stages/     stage tests: `tofu test` with mock_provider per scenario
                            (<stage>/*.tftest.hcl, a scenario's own project-factory/, helper modules
                            in directories beside them), plus text checks of tofu/<stage>/*.tf
openspec/            specs/ (the truth), changes/ (work in progress), config.yaml
docs/                design.md (how it fits together), bootstrap.md, owner-review.md (decisions
                     made without the owner, to review)
site/                the App bootstrap page
```

Names: "stage", not "root", for a numbered `tofu/<n>-<name>/` directory.

Follow Google's Cloud Foundation Fabric FAST
(https://github.com/GoogleCloudPlatform/cloud-foundation-fabric/tree/master/fast) for naming and
layout: anything new (a stage, a config file or folder, a service account, a project's display
name, a label or tag) takes FAST's name and place, checked against FAST's current release, not
memory. Except where `docs/fast.md` keeps Tackler's own way; read it first. Above all, IDs that
are global and permanent (projects, the state bucket, the key ring and keys) are opaque and
random by design, `t49-` and six random characters, never FAST's meaningful names (specs
`unit-projects`, `organization-baseline`, `bootstrap-program`). Where Tackler deviates, say so
in the change (what, and why) rather than deviating quietly, and add it to `docs/fast.md`.
Don't rename what already exists to match FAST inside another change: GCP names and IDs
(projects, service accounts, key rings, state prefixes) are expensive or impossible to change,
so a rename is proposed on its own with its reason and cost, and the owner decides. Open
differences and the plan: tackler#153.

## Rules

- Agents never run Plan or Apply, and never call Google Cloud, GitHub or Gandi for real. Tests
  use fakes (fake gcloud/tofu through an injected `run.Runner`, a fake GitHub API).
- Go: one module, pinned by the `toolchain` line in `go.mod`. Tools are standard library only;
  only the provider has dependencies (`hashicorp/terraform-plugin-framework`,
  `google/go-github`; `hashicorp/terraform-plugin-go` and `hashicorp/go-plugin` direct too, for
  `internal/testsupport/reattach`). Check versions against their registries, not memory.
- Two test suites, both on the exposed API only (`package x_test`): unit tests next to the code
  (`go test ./cmd/... ./internal/...`), behaviour tests in `tests/behaviour/` (`go test ./tests/...`,
  needs `tofu` on PATH). Both run in CI, with Go's test cache kept across runs (ci.yaml: tracked
  files and directories get modification times from their content, `go test` a fixed environment).
  Behaviour tests call the code's API in-process (the package's entry point with what it
  depends on passed in: a `run.Runner` for external programs, API base URLs, environment,
  working directory, standard streams), never a built command binary; external programs are
  faked in-process with `fakecli.InProcess(t).Runner()`. If a behaviour can't be tested through
  the API, restructure the code first so it can.
- Commands so far: `cmd/stage` (`stage plan <stage>`, which refuses a stage whose code would
  adopt an object not in its state with no description (its `import` blocks, found in the code
  before any call, paired by address with the descriptions in `tofu/<stage>/imports/`, read as
  text before any call: a description without its block, a block whose `id` isn't one literal
  string or differs, two blocks for one object stop it; spec `stage-import`); for a stage with
  `import` blocks it reads the state once (`tofu state pull`, never shown), checks each
  description of an object not in the state against the providers' schema after `tofu init`
  (`tofu providers schema -json`, offline: the type, `schema_version`, exactly the schema's
  attribute and block names, no type with a sensitive attribute) and plans a scratch copy of
  the stage whose state is seeded with the described objects (`stage.Seed`, as for an untaint),
  so the sealed plan holds no import; the imports alone make it a stage to apply (`Changes:
  import only`, or `untaint and import only`) and its run page section lists `Objects Apply will
  import:` (address and ID) above the plan,
  stops `2-project-factory` before OpenTofu when what stage 0 hands on
  (`tfvars/0-org-setup.auto.tfvars.json` in the bucket labelled `tackler-role=iac-outputs`, the
  unit folders' IDs, read with the stage's read-only access) is missing or can't be read
  (`handedOn` map), and finds the stage's key on the key ring `KEYRING` by its label `tackler-role=state-<stage>`
  (stage 0 also gets its `state_keys` and `app_keys` from that listing, stage 1's key among them
  while stage 0 makes it (`keyStages`); a later stage's state key
  not on the ring yet is left out, and stage 0 names it from its kept `random_string.state_key`), as Apply does;
  a stage's state is at the place `tofu/<stage>/state-place.json` names (bucket by `tackler-role`
  label, prefix, accounts; no such file stops Plan and Apply), and a state
  still at its `from` place is planned there and sealed as a move, which Apply copies, unchanged
  and never overwriting, before its new plan (spec `state-move`); a stage
  gets the settings it declares (its `variable` blocks: `SEED_PROJECT`, `SEED_PROJECT_NUMBER`,
  `STATE_BUCKET`, `KEYRING`, `ORG_ID`, `BILLING_ACCOUNT`, `ALERT_EMAIL`, the runner's `GITHUB_REPOSITORY_ID`,
  `GITHUB_REPOSITORY_OWNER_ID` and `GITHUB_REPOSITORY_OWNER` (`owner`, stage 2), `SIGNIN_IMAGE`
  (`signin_image`, stage 2)), a declared one missing stops it before any call, and a
  caller's `TF_VAR_` for them never reaches OpenTofu; a stage that declares `outputs_bucket`
  gets iac-outputs' name, found by its label (`foundInputs`); and
  `stage plan-run`, the whole Plan run, run by `.github/workflows/plan.yaml` on a push to any branch but `main` or by hand, which reads every
  stage's descriptions as text before its first call, seals the stage to apply (the record's
  `imports`: address, ID, description path and its SHA-256, sorted by address) and shows its plan ID in a code block with a link to Apply (`GITHUB_SERVER_URL`,
  `GITHUB_REPOSITORY`) (stage 2 leaves out, with `-exclude`, each module whose App or the read-only
  App isn't ready: manifest, client ID, an enabled key version; the run page says what to do,
  and the seal carries the modules left out in `2-github/left-out.json`); given `UNTAINT_STAGE` and `UNTAINT` (plan.yaml's optional inputs
  `untaint-stage` and `untaint`, spec `stage-untaint`) it stops at an earlier stage with changes,
  checks each address is tainted in the named stage's state (`tofu state pull`, never shown),
  plans that stage against an untainted copy in a scratch copy of the stage (local backend,
  removed at the end) and seals it with the addresses, even with no other change;
  `stage apply <stage>`, which plans again against the live objects and applies
  only when that plan agrees with the sealed one and imports exactly the sealed objects, run by
  `.github/workflows/apply.yaml`; given `IMPORTS` (from `plan-id open` only, addresses
  separated by spaces) it stops in this order: the stage's import blocks and descriptions with
  Plan's text checks (on every Apply, `IMPORTS` or not) and each sealed address's description
  found, before any call; after its new plan (refresh on, the `import` blocks in the code, no
  `tofu import`), any import not sealed in either plan, a sealed one the new plan doesn't make
  or makes with another ID; a live object that differs from its description (the plan's
  `provider_name`, the attribute names and values as JSON, `null` unlike `{}`/`[]`/`""`; names
  only, written to the log and the run page's "not imported" section); then the comparison (a
  sealed import agreeing); nothing is imported, no write token got and no image pushed before
  every check passed (an untaint comes before the new plan, as without imports), and the
  refresh-only record of the live objects follows only a plain disagreement of the plans; applying its own plan performs the imports, and the "applied"
  section lists them under `Imported:` (address and ID); when they disagree it applies nothing, lists the differences
  (names only) in the log and on the run page, records the live objects in the state
  (`tofu apply -refresh-only`, the new plan's access, its output not shown; no other stop
  writes the state) and exits 1, so the next Plan shows the change they need; given `UNTAINT` (from `plan-id open` only) it checks them
  again after its other checks and stage 2's read credentials, then `tofu untaint`s each before
  its new plan (plans that disagree leave them untainted, and say so); after stage 0 is applied it
  starts the empty state of each later stage that has none (as that stage's read-write account,
  with its key; a failed attempt tried again after `stage.StartWait`, which tests set to 0);
  stage 2 with a credential per module, read for the new plan
  and write only after the plans agree, all revoked at the end, the modules the sealed plan
  left out left out again, and `SIGNIN_IMAGE_LAYOUT`
  holding the built image, which it pushes after the plans agree and before applying, with the
  read-write token, to each Cloud Run service's image the new plan deploys, only
  `<location>-docker.pkg.dev/<seed>/tackler/…@<SIGNIN_IMAGE>`, blobs the repository lacks then
  the manifest by digest; `stage.Main(r, registry, dir, …)`: `registry` replaces
  `https://<the image's host>` in tests), logic in `internal/stage` (also
  the plan comparison, the `import`-block finder, stage 2's module table, `Seed` (a pulled
  state with described objects added: joins its resource or a new one, lineage kept, serial
  + 1), the schema check (`ParseSchemas`, `Check`) and `LiveDifferences`);
  `internal/importdesc` (descriptions, design.md Decision 1 of `import-declared-state`: a JSON
  object of exactly `to`, `id`, `provider` (as the state writes it), `schema_version` and
  `attributes` (an instance's, as the state holds them); `Read`, `ReadAll`, `CheckPath`,
  `Parse`, `Pair` with blocks by address; messages name files, addresses and attribute names,
  never a value; used by ci's rules, Plan and Apply); `internal/apptoken`
  (GitHub App tokens: logins signed by Cloud KMS through `gcloud`, installation tokens,
  revocation); the App manifests and client IDs in `config/github/apps/<role>.json` and
  `<role>.client-id` (`signin.json`, the sign-in App, has no key and no client-id file: its
  client ID and secret are in the Secret Manager secret `github-app-signin`); `cmd/plan-id` (`plan-id check-run`, `plan-id open <dir>`, Apply's checks of a
  plan ID: the run planned the files Apply has checked out, by the git tree GitHub names for its commit, whatever the commit; `open` checks each recorded description's SHA-256 in the checkout and outputs
  `stage`, `state-generation`, `modules`, `untaint` and `imports` (addresses separated by
  spaces)), logic in `internal/planid` (also the seal, whose record holds the `untaint` list and
  the `imports`); `cmd/ci-track` (ci's track, run by
  `.github/workflows/ci.yaml` after the toolchain: for a pull request (`GITHUB_EVENT_NAME`) it
  lists the files changed from the merge base of `BASE_SHA` and `HEAD_SHA` (`git diff --raw -z`,
  never quoted; git through `run.Runner`); only `maintenance.tf` files and descriptions
  (`tofu/<n>-<name>/imports/*.json`) under `tofu/` changed → it checks the pull request only
  adds whole blocks and new description files (no deleted or renamed file, no mode
  change, a patch header it can't read stops it), runs the maintenance rules on `tofu/`, has `tofu fmt` (not writing) read each
  `maintenance.tf`, lists the added blocks and descriptions (`to` and `id`, never an attribute)
  on the run page and hands on `track=maintenance`;
  anything else, a push, or no change → `track=normal`), logic in `internal/citrack` (also the
  rules' check, `citrack.Check(root)`, which the stage text check runs on the repository);
  `cmd/require-operator` (Admin or
  Maintain only), logic in `internal/operator`; `cmd/manual-issue` (Plan's last step, with the
  job's own `GITHUB_TOKEN`, `issues: write`: from `manual-steps.json`, which `stage plan-run`
  leaves only when it planned stage 2 (the modules left out and why, `[]` when none), opens,
  updates or closes the one issue "Tackler: steps to take by hand" opened by
  `github-actions[bot]`, labelled `tackler:manual` once the label exists; no file, or another
  branch than `main`: the issue is left alone; spec `manual-steps-issue`), logic in `internal/manualissue`; `cmd/cancel-plans` (run by Apply's first job,
  `cancel-plans`, with `actions: write`, before the job `apply` takes the concurrency group
  `tackler-state` at job level: cancels every Setup · Plan run of `main` that hasn't finished, a 409 is
  passed over, any other refusal stops it), logic in `internal/plancancel`; `cmd/requeue-plans`
  (run by Apply's job `apply` right after `require-operator`, once it holds `tackler-state`,
  which Plan and Apply share with `queue: max`: re-runs `main`'s Plan runs created since this Apply
  (`GITHUB_RUN_ID`) started that have finished, so they run after it; spec `requeue-plans`),
  logic in `internal/planrequeue`; `cmd/sweep-branches` (run by
  `.github/workflows/sweep-branches.yaml` after every push to `main`, daily and by hand, with
  the job's own token, `contents: write` and `pull-requests: read`: deletes each merged pull request's head branch that
  hasn't changed since the merge, unless protected, `main` or in an open pull request, and lists
  every other branch with why it was kept; a refused delete doesn't stop the others; spec
  `branch-sweep`), logic in `internal/branchsweep`; `cmd/gcp-bootstrap` (the one-time bootstrap
  program, run by hand in Cloud Shell; `PLAN=1` previews it, no argument: it sets
  up a new organization (downloads the pinned OpenTofu and checks its SHA-256, refuses a seed
  project with Tackler's objects, keeps names and a passphrase-encrypted local state under
  `~/.tackler-bootstrap/<PROJECT>/`, applies the whole of stage 0 (`ALERT_EMAIL` among its settings, never printed), moves the
  state to stage 0's place (`state-place.json`; its bucket found by label) under stage 0's key,
  starts the empty states of `2-project-factory` and `2-github` at theirs (only if missing, never touched afterwards, each with its own stage's key),
  prints the lines of `bootstrap.env` to commit on the branch `environment` (only this
  organization's settings, no code, protected as `main`), which Plan, Apply and App import read; a stopped run is
  picked up by running it again), logic in `internal/bootstrap`;
  `cmd/app-import` (run by `.github/workflows/app-import.yaml`: the setup page's string
  `<App name>:<one-time code>` → the App's private key as a new version of its Cloud KMS key, or for the sign-in App
  its client ID and secret as a new version of `github-app-signin` through Secret Manager's
  REST API (`SECRETMANAGER_API_URL`), its key dropped unused; before redeeming the code it
  finds every App's key but the sign-in App's, makes the import job and asks Secret Manager
  whether the run may add a version; the App must be named in a manifest, owned by the
  repository's owner, with exactly its permissions, and, where GitHub's answer holds them, not
  public, no webhook URL, its manifest's callback and redirect URLs), logic in
  `internal/appimport`; `cmd/terraform-provider-github` (Tackler's OpenTofu provider, `tunnel49.local/tackler/github`,
  installed from a filesystem mirror; resources `github_label`, `github_repository` (created with a README or from
  a `template` of the owner, used only at creation; visibility set back, a new name renames in place; destroy only forgets
  and a 404 fails the read, so it never deletes or re-creates a repository; import by name), `github_issue_type` (an organization's issue type, `id` its node ID; updated through GraphQL `updateIssueType` with the changed fields only, since REST's update is a `PUT`; destroy writes nothing; import by name), `github_project` (an existing org Project by `number`: `title` and `short_description` through GraphQL `updateProjectV2`, changed fields only; never creates or deletes one; import by number), `github_project_status_options` (the options of an existing Project's Status field, the whole list through GraphQL `updateProjectV2Field` with the IDs of the options that stay; an option the plan didn't show fails the apply; import by the project's number), `github_project_view` (one view of an existing Project: made through REST, the only call that takes a grouping, read, renamed, refiltered and deleted through GraphQL; a new layout or grouping replaces it; destroy deletes it; a grouping by the issue `Type` field, which GraphQL doesn't show, keeps its recorded value; import by `<project number>/<view number>`), `github_project_repository` (one repository linked to an existing Project, so the Project shows in its Projects tab; an existing link is adopted, destroy unlinks, a new project or repository replaces it; puts no issue on the Project; import by `<project number>/<repository>`), `github_repository_ruleset` (one branch ruleset: name, enforcement, patterns, `rules` (`deletion`, `update`; another live rule is shown there and removed) and `required_checks` (check name to App ID), set with one `PUT` that leaves the bypass list as it is; destroy deletes it; import by `<repository>/<ruleset ID>`) and `github_repository_settings` (an existing repository's
  `delete_branch_on_merge` and optional `pull_request_creation_policy`, `squash_merge_commit_title`/`_message` and `merge_commit_title`/`_message` (a message written with its title), `has_wiki`, `allow_squash_merge`, `allow_merge_commit`, `allow_rebase_merge`, `allow_auto_merge`, `issue_creation_policy` (only in GraphQL: `updateRepository`) and `topics` (the whole set, by `PUT`); never creates or deletes a repository, destroy writes nothing, a
  setting GitHub leaves out of its answer keeps the state's value; an import that can't see it fails), import by `<repository>/<name>` and `<repository>`, writing nothing; requests to `GITHUB_API_URL`; `PATCH` of changed fields only), logic in
  `internal/githubprovider`; `cmd/build-provider` (Plan's and Apply's step before the sign-in:
  builds the provider from the checkout, `-trimpath -buildvcs=false`, into a packed mirror under
  `RUNNER_TEMP`, hands on `TF_CLI_CONFIG_FILE` through `GITHUB_ENV`), logic in
  `internal/providerbuild` (also `Version`, read from `tofu/2-github/versions.tf`, the one
  source); `cmd/build-signin-image` (Plan's and Apply's step before the sign-in: builds
  `cmd/signin` reproducibly onto the base pinned in `internal/signinimage/base-image`, read
  anonymously by digest, into an OCI image layout under `RUNNER_TEMP`; hands on `SIGNIN_IMAGE`
  (the digest) and `SIGNIN_IMAGE_LAYOUT` through `GITHUB_ENV`; writes to no registry), logic
  in `internal/signinimage` (`Main(r, registry, dir, …)`, `Build`, `OpenLayout`, `Push`, the
  one `PUT`s allowed); `cmd/signin` (the sign-in web service, deployed by stage 2 on Cloud Run: the approver signs in with
  GitHub and sees the installed Apps; the sign-in under way sealed in its cookie, sessions in
  memory, the secret read per use, failed revocations tried again; `/setup?app=<name>` creates
  the sign-in App from `SIGNIN_MANIFEST` and any other App from `APP_MANIFESTS` (plain `/setup`
  leads to `/`), and
  shows `<App>:<code>` to import; signed in, each App's row has a `✓`/`✗` column per check (created, key imported
  (read from Cloud KMS: `KEYRING`, `APP_KEYS`, `APP_IMPORT_URL`), installed (`⚠` on
  too few repositories), permissions)), logic in
  `internal/signin` (`signin.New(Config)`, an `http.Handler` with `Sweep`, `Stop` and `Server`); `internal/run` runs an external command (`run.Runner`; `run.Exec` starts the real program, `Command.Stdin` its standard input;
  `Result.Failed` carries its standard error); `internal/annotate` (`::error::` lines that keep
  every line; `Span`, a run page's code span that a backtick can't break), `internal/runpage` (the one writer of the run page: `Append` writes a section to
  `GITHUB_STEP_SUMMARY` and its log copy first, `Log` the copy alone, `Text` the plain text), `internal/ghanswer` (GitHub's own message for an error answer). Test
  support: `internal/testsupport/fakecli` (fake gcloud/tofu answered in-process, `InProcess(t)`
  and `Fake.Runner()`, that record calls; refuse
  `gcloud … set-iam-policy` whatever is scripted (`RefusedExit`, `Call.Refused`); `Rule.Dir`
  matches a working directory; `Answer.ArgFiles` writes to the file an argument names, as a KMS
  signature; `Answer.ReadArgFiles` keeps what such a file held in `Call.ArgFileContents`; `Rule.Ending`
  matches a call's last argument; `Rule.Only(n)` answers only its first n matching calls; `Call.Stdin` holds what it got on standard input; `TofuArchive` packs the fake `tofu` as a stand-in OpenTofu release `.tar.gz`, with
  its SHA-256, whose extracted `tofu` the Runner answers by its base name), `internal/testsupport/githubapi` (fake GitHub API: serves workflow runs (`SetRun`; listed by
  workflow file and status or conclusion, with `created_at` and `run_started_at`; cancelled: 202, or 409 for a completed run;
  re-run: 201, or 403 for a run not completed) and roles (`SetRole`), GitHub Apps (`SetApp`: installations, installation tokens checked against the
  App's permissions and key signature, revocation; `RefuseToken`, `FailRevoke`, `Tokens()`),
  repositories, their settings, labels and issues (`SetRepo`, `SetRepository` and `Repository` (visibility, template,
  README; created by `POST /orgs/…/repos` or generated from a template, renamed by `PATCH`), `SetRepoSettings`, `RepoSettings`,
  `HideMergeSettings`, `HideIssuePolicy` (who may open issues, on `/graphql` only), `SetTopics`, `Topics`, `SetLabel`, `LabelIssue`, `IssueLabels`,
  `SetIssue`, `Issues` (issues listed by state and creator, opened as `github-actions[bot]`,
  edited; a label an issue names that the repository lacks is created, as GitHub does),
  `DeleteLabel`, `Labels`; organizations' issue types (`SetIssueType`, `DeleteIssueType`, `IssueTypeNamed`, `TypeIssue`, `IssueTypeOf`; REST list and create, and `POST /graphql` for `updateIssueType` only); organizations' projects (`SetProject`, `ProjectNumbered`; REST `GET /orgs/{org}/projectsV2/{number}`, its fields and items' values (`SetProjectField`, `ProjectFieldNamed`, `SetProjectItem`, `ProjectItem`), `updateProjectV2` and `updateProjectV2Field` on `/graphql`; views (`SetProjectView`, `DeleteProjectView`, `ProjectViews`): REST create, GraphQL query, `updateProjectV2View`, `deleteProjectV2View`; linked repositories (`LinkProjectRepository`, `UnlinkProjectRepository`, `ProjectRepositories`, `RepositoryNodeID`): GraphQL query, `linkProjectV2ToRepository`, `unlinkProjectV2FromRepository`; `DeleteProject`); branches and pull requests (`SetBranch`, `SetPull`, `Branches`; listed a
  page at a time, a branch deleted); rulesets by ID (`SetRuleset`, `Ruleset`, `Rulesets`, `DeleteRuleset`); `HideRepo` answers 404 for a repository, `FailWrites` fails every
  request but a GET or a GraphQL query), manifest codes (`SetConversion`, answered once), the web flow (`SetSignIn`: the code's
  exchange, `GET /user`, user-token revocation, on its own address `WebURL()` (the API's
  `URL()` doesn't serve `/login/oauth/…`); `SetInstallations`, `FailPath` (`StopFailingPath`),
  `RedirectPath`, `HangPath` never
  answers until the client gives up or the test ends), records requests), `internal/testsupport/metadataserver`
  (fake metadata server for the sign-in service: `SetToken`, `Fail`), `internal/testsupport/cloudkms`
  (fake Cloud KMS for the sign-in service: `SetKey`, `Fail`, `Requests`) and `internal/testsupport/secretmanager`
  (one fake Secret Manager API for both: the sign-in service's latest version (`SetLatest`,
  `RemoveVersions`, `StopFailing`), app-import's permission test and `addVersion` (`SetSecret`, `Versions`,
  `RefuseAdd`, its `Token`); `Fail(code, status, message)`, records requests), `internal/testsupport/tofuplan`
  (builds `tofu show -json` documents for the fake tofu), `internal/testsupport/registry`
  (stand-in container registry: an anonymous read side (`AddManifest`, `AddBlob`, `Serve`,
  `FailManifests`) and Artifact Registry's write side for basic auth
  `oauth2accesstoken:<token>` (`AcceptPushes`, `Manifest`, `Blob`, `RefusePushes`,
  `SendUploadsTo`), `Requests`, `Digest`), `internal/testsupport/inproc`
  (`Invoke` calls an entry point `Main(runner, dir, args, env, stdout, stderr)` in a fresh working
  directory with temporary `GITHUB_OUTPUT`/`GITHUB_STEP_SUMMARY`; `Invocation.Prepare` for what
  `Files` can't express; `Result`), `internal/testsupport/reattach` (serves a provider in the test
  process for tofu through `TF_REATTACH_PROVIDERS`) and `internal/testsupport/cachekey` (reads
  the files and variables a test hands to tofu or go, so they key Go's test cache) and
  `internal/testsupport/specrun` (the spec runner, a copy of loom's `internal/specrun`: runs a
  spec's scenarios as subtests, each GIVEN/WHEN/THEN/AND step through a step definition matched
  by its text, values in backticks as `{}`; change it in loom first; so far it runs
  `require-operator`'s spec, `tests/behaviour/require-operator/steps_test.go`). Workflow tests read `.github/workflows/` as text in
  `tests/behaviour/workflows/`.
- Stage code: `tofu/0-org-setup/` (who may do what in Google Cloud, and the organization
  baseline; no data source, every name from an input or main's fixed name but the logs
  project's `random_string.logs` and a state key the inputs don't name (`random_string.state_key`), `alert_email` sensitive with a null default (the contact
  refuses a plan without it), grants refer to stage 0's resources (`.email`, `.id`, `.name`), built and
  tested only until request 6 adopts it; unit folders have `prevent_destroy`). Its tests run under
  `go test ./tests/...`: `tests/behaviour/stages/` copies the stage and `config/` to a temporary
  tree, runs `tofu init -backend=false` once (provider `hashicorp/google` from the registry,
  plugin cache) and `tofu test` with `mock_provider` per scenario file, with no Google
  credential and proxies pointed at a closed port; `own_tests_test.go` also runs
  `tofu/<stage>/tests/*.tftest.hcl`. Grants are read by address (design.md Decision 6 of
  `stage-0-access`); a new grant resource needs the tests' address list to grow. Test files give
  the resources grants refer to stand-in values (`override_resource`), mostly the same set;
  a resource added later gets one only in the files that check it (as `key_lister`),
  since tofu 1.13 refuses an override of a resource the stage doesn't have yet. Exceptions in
  stage 0: every file that plans the audit sink gives its `writer_identity` a stand-in (the
  provider checks a grant member's form at plan), and `tackler-web`'s (`google_service_account.web`)
  `email` and `name` (the provider checks a service account grant's `service_account_id` form),
  and every file that plans the whole stage gives `alert_email`.
  `tofu/2-github/` (the sign-in service in signin.tf: its plan fails when
  `config/github/apps/signin.json`'s callback isn't the service's address, so the harness gives
  stage 2's copy the test inputs' callback; GitHub through Tackler's provider; labels from
  `config/github/labels.yaml`, keyed `<repository>/<name>`, a rename needs a `moved` block in
  `maintenance.tf`;
  repository settings from `config/github/repos.yaml`, keyed by repository, and their own rulesets
  from `config/github/rulesets.yaml`, keyed `<repository>/<name>` (`modules/repos`);
  GitHub Projects from `config/github/projects.yaml`, keyed by Tackler's name for them (`modules/planning`);
  each GitHub module only its own `github.<module>` and ephemeral `token_<module>`; no data
  source); `tofu/2-project-factory/` (unit projects from `config/gcp/project-factory/`,
  `modules/unit` → `modules/project` (random kept ID, `prevent_destroy`, APIs never turned
  off); its one data source reads `tfvars/0-org-setup.auto.tfvars.json` from the bucket its
  input `outputs_bucket` names, a unit not handed on is a named warning). For stage 2-github the
  harness serves the provider in-process (`reattach`) and gives stage 2's tofu a CLI configuration
  with an empty mirror for `tunnel49.local/*/*` (others direct, or from the filesystem mirror a
  local `TF_CLI_CONFIG_FILE` names), for `mock_provider "github"`; `liveStage` runs plain
  tofu with the served provider against the fake GitHub API.
- Never hide an upstream error (spec `upstream-errors`): when gcloud, OpenTofu or the GitHub API
  fails, the stop or warning holds its own message (`run.Result.Failed` for a program's standard
  error, `ghanswer.Message` for GitHub's answer, the transport's reason when GitHub can't be
  reached), written with `annotate.Error` so every line reaches the run page. Never standard
  output (it can hold a token or a state), never a credential or secret. A test of each failure
  checks that the upstream message is in the log.
- The run page is the overview, the log is for troubleshooting (spec `run-log`): every section
  a command writes to the run page goes through `internal/runpage`, which writes the same content
  to the log as plain text (tables as a line per row, `Column: value`), fenced by
  `::stop-commands::` so no line acts as a workflow command; `stage` and `ci-track` on standard
  error, `app-import` on standard output. Nothing lives only on the run page. No workflow writes
  to the run page itself.
- Every production failure (a Plan or Apply that fails against the real Google Cloud or GitHub)
  gets a test that reproduces it, in the change that fixes it or, where the fakes can't express
  it yet, in the test-scaffold issue that makes them able to (tackler#128).
- Before an irreversible step (a one-time code, a delete), check everything that can fail
  first, so a failed run leaves nothing used up.
- Specs and behaviour tests state outcomes; mechanics (exact calls, flags, environments) go in
  the change's design.md and get unit tests next to the code.
- No whole-object overwrites (spec `object-writes`): no `set-iam-policy`/`setIamPolicy`, no
  `PUT` but the sign-in image push's two (a blob and a manifest by digest, to a registry) and
  the GitHub provider's updates of one ruleset by its ID and of one repository's topics (GitHub's
  only calls for them), stage code grants only with `google_*_iam_member`; no Gandi resource in stage
  code. Checked by
  `tests/behaviour/object-writes/`, the stage text check and the stand-in `gcloud`.
- State maintenance (spec `state-maintenance`): `import`, `moved` and `removed` blocks only in
  a `maintenance.tf` of a stage directory or a module directory under it (`import` only in the
  stage's own), which holds nothing else but comments and blank lines; each block with a
  comment directly above whose first line is `# YYYY-MM-DD: <why>`; `removed` always with
  `lifecycle { destroy = false }`. An `import` block for an object not in the state needs a
  description (spec `stage-import`): `tofu/<n>-<name>/imports/<YYYY-MM-DD>-<name>.json`, only
  there, one per block, paired by `to` with the same `id`, complete for its type as the state
  would hold it, no type with a sensitive attribute (descriptions are public). ci has two
  tracks: a pull request that changes only `maintenance.tf` files and descriptions under
  `tofu/`, and only adds whole blocks and new description files, takes the maintenance track
  and skips the unit and behaviour tests, the OpenSpec validation and actionlint; anything else
  runs everything. A block tied to a code change goes in that change's (normal) pull request;
  blocks are removed in a normal pull request.
- Tokens are ephemeral variables. No secrets in GitHub, config or state.
- PRs follow tunnel49/loom's docs/conventions.md (Conventional Commit titles, the headings of
  `.github/pull_request_template.md`, a last paragraph with `Closes #N`); the check
  `pr-title / pr-title` enforces them (spec `pull-request-description`).
- YAML files end in `.yaml`, except the OpenSpec files it names itself.
