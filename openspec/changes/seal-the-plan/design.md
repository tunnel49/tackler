# Design

## Context

Change 2 (spec `plan-run`, archived as `2026-12-11-plan-stops-at-first-changed-stage`) built
`stage plan-run` (`cmd/stage`, logic in `internal/stage`): it plans the stages in order, stops at
the first with changes, and reports at most one stage to apply (`stage`, `changes`, `modules`,
`state-generation` in `GITHUB_OUTPUT`, a "Stage to apply" section on the run page). Only that
stage keeps `tofu/<stage>/plan.tfplan`. `.github/workflows/plan.yaml` signs in once and runs the
command; it has no `if:`, and its permissions are `contents: read` and `id-token: write`. Nothing
is sealed or kept for Apply. Behaviour tests run built binaries with the fake `gcloud` and `tofu`
of `internal/testsupport/fakecli` through `internal/testsupport/clitest`; there is no fake
GitHub API on this branch. Motivation: proposal.md, Why.

How main seals (read on `origin/main`, names kept here unless said otherwise):
- `cmd/plan-id` with `seal`, `check-run <run.json>` and `open <dir>`; logic in `internal/planid`.
- `seal` runs as a workflow step behind `if: steps.p0.outputs.changes == 'true' || …`, writes
  `tofu/plan-meta.json` (`run_id`, `head_sha`, `refresh`, `changes` and `generation` per root,
  `modules`) and hashes every sealed file under `tofu/` (`plan-meta.json`, `*/plan.tfplan`,
  `*/.terraform.lock.hcl`, `*/.terraform/**`): SHA-256 over sorted lines
  `<path>\0<sha256 of content>\n`, plan ID `<run id>-<first 16 hex digits>`. An upload step
  behind the same `if:` keeps those globs as artifact `plan` for one day.
- In Apply, a shell step reads the run with `gh api` into a file; `check-run` checks it (run,
  repository, path `.github/workflows/plan.yaml`, branch main, event push or workflow_dispatch,
  completed and success, head SHA = `GITHUB_SHA`, "main has moved … run Setup · Plan again");
  `download-artifact` unpacks into `tofu/` over the checkout; `open tofu` hashes the sealed
  patterns there, ignoring everything else, and checks the record's run and commit.

What differs now (change request 3): one stage, no refresh kind, nothing outside the seal is
accepted (DECISIONS.md A3), and no workflow condition decides whether to seal.

## Goals / Non-Goals

**Goals:**
- Every decision of sealing (whether, what, which ID) is in `stage plan-run`; every decision of
  accepting a plan ID is in `plan-id`. Behaviour tests reach each outcome; unit tests pin the
  mechanics below (Decision 8).
- The sealed set is exactly what Apply will lay over its checkout, and `plan-id open` accepts
  nothing else.

**Non-Goals:**
- `apply.yaml` and Apply itself (signing in, the drift check, tokens, `tofu apply`): a later
  request. This change gives it the two checks and says how they are meant to be wired
  (Migration Plan).
- Who may start Apply (the `approved` mapping in Google): unchanged, main's stage 0.
- Sealing in `stage plan <stage>`: a single-stage plan is for people and tests; only the Plan
  run seals.

## Decisions

### 1. `stage plan-run` seals; there is no `plan-id seal` step

**Chosen:** after the last stage it plans, and only when that stage has changes, `stage plan-run`
seals it itself (code in `internal/planid`, called from `internal/stage`). With nothing to apply,
or when the run stops, it seals nothing and removes any `sealed-plan/` it finds. The workflow
keeps `sealed-plan/` with an upload step that has no condition and is a no-op when the directory
doesn't exist (Decision 5).

Why: the owner's rule (change 2) that the "is there anything to apply" decision is the command's
and the workflow has no `if:`. The record's facts (stage, generation, modules, run, commit) come
from the same process that planned, so they never pass through workflow expressions.

**Alternatives rejected:**
- main's `plan-id seal` step behind `if: …changes == 'true'`: the decision would be in untested
  YAML, against `plan-run`'s "no conditions" requirement.
- An unconditional `plan-id seal` step that reads `plan-run`'s outputs through `env:` and does
  nothing when `stage` is empty: testable, but the facts sealed would be copied through the
  workflow, and the run's outputs would become an interface to keep stable for no gain.

### 2. What is sealed, and where

`sealed-plan/` in the current directory (the repository root in the workflow), written fresh:

```text
sealed-plan/
  plan-meta.json
  <stage>/plan.tfplan            copy of tofu/<stage>/plan.tfplan (required)
  <stage>/.terraform.lock.hcl    copy, when tofu/<stage>/ has one
  <stage>/.terraform/**          copy of every regular file under tofu/<stage>/.terraform/
```

Copies, not moves: `tofu/<stage>/plan.tfplan` stays where `plan-run`'s scenarios expect it.
Symbolic links under `.terraform/` (OpenTofu's plugin cache can link providers) are followed
when copying, so the seal holds regular files only. Only the stopping stage is sealed: the
earlier stages were initialised too, but Apply never uses their files, and sealing them would
put files outside what Apply lays over its checkout.

Order in the run: at the start, with the stale saved plans, `sealed-plan/` is removed. After the
last stage is planned and before results are written: seal, hash, ID. If sealing or writing the
results fails, the run stops and removes `sealed-plan/` (and the saved plan, as before).

The record `plan-meta.json` (main's name), written with `json.MarshalIndent` (two spaces) and a
final newline:

```json
{
  "run_id": "555",
  "head_sha": "aaaabbbbccccddddeeeeffff0000111122223333",
  "stage": "1-resman",
  "state_generation": "1700000000000002",
  "modules": ["labels", "repos"]
}
```

`modules` is always an array (`[]` for none), sorted, as `plan-run` reports them. No `refresh`,
no per-stage maps (request, "Do not carry over"). `run_id` and `state_generation` are strings,
as GitHub and Cloud Storage give them.

### 3. Hash and plan ID (main's)

- Sealed paths, relative to the sealed directory, `/`-separated: `plan-meta.json`;
  `<stage>/plan.tfplan`; `<stage>/.terraform.lock.hcl`; `<stage>/.terraform/<anything>`.
- Hash: SHA-256 over the sealed files sorted by path, one line each:
  `<path>` + `\x00` + `<hex SHA-256 of the content>` + `\n`. Paths are in the hash, so adding,
  removing or renaming a file changes it; contents are, so changing one byte changes it. File
  modes and times are not in it (the artifact doesn't keep them).
- Plan ID: `<GITHUB_RUN_ID>-<first 16 hex digits of the hash>`, lower case.
- Parsing: trim Unicode white space, lower-case, then
  `^([1-9][0-9]{0,19})-([0-9a-f]{16})$`. A run number has no leading zero, so the run number
  read from the ID compares with the record's as a string. Anything else is refused with
  `<value> is not a plan ID: a plan ID is <run number>-<16 hex digits>, as the Plan run's page shows it`,
  where `<value>` is Go-quoted (`%q`) and cut to 80 characters, so a line break or `::` in it
  can't start a workflow command.

### 4. Settings of `stage plan-run`

Added to the run settings checked before any stage (with the existing ones, every problem in
one message): `GITHUB_RUN_ID` (`^[1-9][0-9]{0,19}$`) and `GITHUB_SHA` (40 or 64 lower-case hex
digits; SHA-256 repositories have 64). GitHub Actions sets both in every job. They are checked
even when no stage will have changes: the run can't know that before planning, and a setting is
checked before anything is called.

### 5. Workflow: keep the seal for a day

One step after the step that runs `stage plan-run`:

```yaml
      # Keeps what stage plan-run sealed for Apply. When there is nothing to apply, the command
      # sealed nothing and this keeps nothing: no condition here.
      - name: Keep the sealed plan for Apply (one day)
        uses: actions/upload-artifact@<commit hash> # <version>, checked against its releases
        with:
          name: plan
          path: sealed-plan/
          include-hidden-files: true   # .terraform and .terraform.lock.hcl
          retention-days: 1
          if-no-files-found: ignore
```

A single directory as `path` makes it the artifact's root, so the artifact holds
`plan-meta.json` and `<stage>/…` as sealed. `upload-artifact` (v4 and later) uses the runner's
own artifact token and needs no `permissions:` entry, so `plan-run`'s permission scenario is
unchanged. The step runs only when `stage plan-run` succeeded (the default), so a stopped run
keeps nothing either way. Tests read the file as text (`tests/behaviour/workflows/`).

### 6. Command `plan-id` (main's name)

`cmd/plan-id/main.go` calls `planid.Main(args, env, stdout, stderr)`; logic in `internal/planid`.
Usage `usage: plan-id check-run | plan-id open <dir>`, exit 2, nothing else done. Refusals: exit
1, one `::error::<message>` line on stderr. Settings come from the environment so a value typed
by the approver never reaches a shell command line (main did the same with `PLAN_ID`).

**`plan-id check-run`** (no argument). Settings: `PLAN_ID`, `GITHUB_REPOSITORY` (`<owner>/<name>`),
`GITHUB_SHA` (as in Decision 4), `GITHUB_API_URL` (absolute `http` or `https` URL; Actions sets
`https://api.github.com`), `GITHUB_TOKEN`, `GITHUB_OUTPUT`. Missing or malformed settings are
named together; a present but malformed `PLAN_ID` gives the "is not a plan ID" message. Then
exactly one request:

```text
GET <GITHUB_API_URL>/repos/<GITHUB_REPOSITORY>/actions/runs/<run number>
Authorization: Bearer <GITHUB_TOKEN>
Accept: application/vnd.github+json
X-GitHub-Api-Version: 2022-11-28
```

with a 30-second timeout and no redirects followed (a redirect is "can't read"). 404 → `plan run
<n> not found in <repo>`; any other non-200, a body that isn't JSON, or a body whose `id` isn't
the run number → `can't read plan run <n> (<status or cause>)`. From the body it reads `id`,
`path`, `head_branch`, `head_sha`, `event`, `status`, `conclusion`, `repository.full_name`, and
checks in this order, refusing at the first that fails:

| Check | Message (contains) |
|---|---|
| `repository.full_name` = `GITHUB_REPOSITORY` | `run <n> is of <full_name>, not <repo>` |
| `path` = `.github/workflows/plan.yaml` | `run <n> is not a Plan run (<path>)` |
| `head_branch` = `main` | `run <n> did not plan main (branch <head_branch>)` |
| `event` ∈ {`push`, `workflow_dispatch`} | `run <n> was not started by a merge to main or by hand (<event>)` |
| `status` = `completed` | `run <n> has not finished (<status>)` |
| `conclusion` = `success` | `run <n> did not succeed (<conclusion>)` |
| `head_sha` = `GITHUB_SHA` | `main has moved since plan run <n> (planned at <12>, main is now at <12>): run Setup · Plan again and apply its new plan ID` |

Accepted: `run=<n>` appended to `GITHUB_OUTPUT` (for `download-artifact`'s `run-id`), and
`Plan run <n> is a finished plan of main at <12>.` on stdout. The token is never printed; it is
already masked by the runner, and error messages carry the status, not the response body.

What "before using any credential" means here: the only credential `check-run` uses is the
Apply job's own `GITHUB_TOKEN`, to read the run; Apply's Google sign-in, App tokens and Gandi
token come after both checks (Open Questions 3).

**`plan-id open <dir>`**. Settings: `PLAN_ID`, `GITHUB_SHA`, `GITHUB_OUTPUT`. In order, refusing
at the first failure, with nothing written before the last step:

1. Parse the plan ID.
2. `<dir>` must exist and not be empty (`<dir> holds no sealed plan`).
3. Walk `<dir>` with `Lstat` (links are not followed): every entry must be a directory or a
   regular file whose path is a sealed path (Decision 3) under the one stage directory;
   anything else, a symbolic link included, is refused with
   `<path> is not part of the sealed plan`. A directory outside the stage directory is refused
   the same way, empty or not; an empty directory inside it carries nothing and is ignored (it
   isn't placed), so a sealed file removed together with the directories it leaves empty is
   caught by the hash in step 4, as "don't match". Which top-level directory is the stage's is taken from the `stage` field of
   `plan-meta.json` (a missing or unreadable record is step 5's "malformed"), read here only to
   tell that directory from others (so `0-bootstrap/plan.tfplan` beside `1-resman/` is named);
   nothing from the record is reported or trusted before step 4.
4. Hash; compare with the ID's 16 digits:
   `the files of plan run <n> don't match plan ID <id>: apply only a plan ID that a Plan run showed`.
5. Read the record strictly (unknown fields refused; `stage` one of the three stages and equal
   to the top-level directory; `state_generation` digits; `modules` lower-case names): a bad
   record is `the record of the sealed plan is malformed`, without its content.
6. `run_id` = the ID's run number, else `the sealed plan is of run <run_id>, not <n>`;
   `head_sha` = `GITHUB_SHA`, else `the sealed plan was planned at <12>, main is now at <12>: run Setup · Plan again`.
7. `tofu/<stage>/` must exist in the current directory (`unknown stage <stage>`).
8. Copy every sealed file of the stage to `tofu/<stage>/<same path>`, creating directories, mode
   0644, and 0755 for files under `.terraform/providers/` (the artifact loses the executable
   bit, and OpenTofu runs the provider binaries). The record is not copied.
9. Append `stage=<stage>`, `state-generation=<generation>`, `modules=<modules joined by ",">`
   to `GITHUB_OUTPUT` (the same forms as `plan-run`'s outputs); print
   `Plan <id> matches its files.` on stdout.

Messages before step 9 never include the record's stage, generation or modules ("tells Apply
nothing"); step 7's `unknown stage` is the one exception, and it can only name one of the three
stages.

### 7. Test support: a fake GitHub API

New `internal/testsupport/githubapi` (test code, standard library only, its own unit tests in
`package githubapi_test`): an `httptest.Server` started per test, whose URL the test passes as
`GITHUB_API_URL` to the built `plan-id` (through `clitest.Options.Env`). It serves
`GET /repos/{owner}/{repo}/actions/runs/{id}` from runs the test sets (`SetRun(repo, Run)`, a
struct with the eight fields above; `Run.JSON` override for a raw body), answers 404 for an
unknown run, can be told to fail every request with a status and body, and records every
request it gets (method, path, the bearer token) for `Requests()`; any other path is recorded
and answered 404, so a stray request shows up in the record. It never forwards anything.

`clitest` gains one option, test code: `Options.Prepare func(t testing.TB, dir string)`, run in
the working directory after `Dirs` and `Files` are written and before the command starts, for
what `Files` can't express (copying a sealed directory with its bytes, making a symbolic link,
removing a file). Behaviour tests make "a sealed plan" by running the built `stage plan-run`
with the fakes and copying its `sealed-plan/` into the next run's `fetched/` with `Prepare`; they
read the plan ID from the run page. They don't compute hashes themselves.

`fakecli` is unchanged: `Answer.Files` already creates files, with their parent directories,
relative to the call's directory; the behaviour tests use it to make `tofu init` leave
`.terraform.lock.hcl` and
`.terraform/providers/registry.opentofu.org/hashicorp/google/6.0.0/linux_amd64/terraform-provider-google_v6.0.0`
(contents naming the stage).

### 8. Mechanics left to the design, covered by unit tests

Specs state outcomes; these get unit tests in `internal/planid` (and `internal/stage` for the
run's part), red first, in the task of the scenario they serve:
- the hash line format, sort order and the 16-digit cut; the same files give the same hash
  whatever order the directory lists them in;
- ID parsing: white space and case, leading zero, length bounds, the quoted and cut value in the
  message;
- the sealed-path rule (which relative paths are sealed) and the seal's copy (links followed,
  only the stage's files, lock and `.terraform` optional, `plan.tfplan` required);
- the record's exact JSON (field names, indentation, `[]` for no modules) and its strict reading;
- the run check's order and messages, given a decoded run; the HTTP request (method, path,
  headers, no redirect, timeout) against an `httptest.Server` in the unit test;
- `open`'s order of checks, the `Lstat` walk, file modes on placing, and that nothing is placed
  or written when any check fails;
- `plan-run`: `sealed-plan/` removed at the start and on every stop, written only when a stage
  has changes, after planning and before results; a failure writing results removes it.

### 9. Settled while building

Details the decisions above left open, as built (each pinned by unit tests):
- `stage plan-run` removes `sealed-plan/` as its very first action, before the settings check,
  so a stop on bad settings also leaves none (Decision 2 said "at the start, with the stale saved
  plans", which come after the settings check).
- `check-run`'s "can't read" causes: `status <n>`, `not JSON`, `the answer is not run <n>`, or
  the transport error on one line.
- Forms: `GITHUB_REPOSITORY` is `^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`; module names in the record
  are `^[a-z][a-z0-9_-]*$`; a record `run_id` or `head_sha` of the wrong form is "malformed".
- `open` on a `<dir>` that is itself a symbolic link says it holds no sealed plan; a failure
  while placing says `can't place <path>: <cause>`.

## Risks / Trade-offs

- [The approver's GitHub token is the approval] → unchanged from main (docs/design.md on main,
  "Precondition"); `plan-id` adds no way around it.
- [Provider binaries are large (the google provider is ~100 MB)] → as on main; one stage's
  providers, kept one day.
- [`.terraform/` holds more than providers (`terraform.tfstate` with the backend settings, module
  copies)] → sealed whole, as on main: Apply needs it as Plan left it, and none of it holds a
  credential (tokens reach OpenTofu through the environment only).
- [`plan-id open` fails halfway through placing files] → the command stops with exit 1 and the
  Apply job ends before signing in; the checkout is a throw-away runner workspace.
- [A re-run of a Plan run keeps its run number but makes a new seal] → the old plan ID no longer
  matches what can be fetched and is refused; the run page of the new attempt shows the new ID.
  Plan again rather than re-running.
- [`if-no-files-found: ignore` also hides a run that should have sealed but didn't] → that would
  be a bug in the command, caught by its behaviour tests; Apply then can't fetch the artifact and
  stops.
- [`GITHUB_API_URL` is a setting, so a test can point it at a fake] → in Actions the runner sets
  it; the token goes only to that address, and redirects are not followed.
- [The `plan-run` spec's Purpose conventions don't mention the run's number and commit, the lock
  file and provider binary `tofu init` leaves, or `sealed-plan/` after a stop] → the modified and
  added requirements state them; at archive the Purpose is updated (tasks.md, Workflow
  follow-up).

## Migration Plan

Nothing live changes: the Plan run, on this branch run only by hand, additionally uploads an
artifact `plan` that nothing reads. The later Apply change wires `plan-id` into `apply.yaml` as:
checkout at main; `plan-id check-run` (env `PLAN_ID: ${{ inputs.plan }}`,
`GITHUB_TOKEN: ${{ github.token }}`, `permissions: actions: read`); `actions/download-artifact`
with `name: plan`, `run-id: ${{ steps.<check>.outputs.run }}`, into an empty directory outside
`tofu/` (for example `${{ runner.temp }}/plan`); `plan-id open "$RUNNER_TEMP/plan"`; only then
the Google sign-in. Rollback: remove the upload step; `stage plan-run` still writes
`sealed-plan/`, which nothing reads.

## Open Questions

None blocks this change; each was decided so the rebuild could go on overnight, and each is to
be appended to docs/owner-review.md (tasks.md, last group).

1. **(decided, owner to review) `stage plan-run` seals; no `plan-id seal`.** Main's `seal`
   subcommand and step are not kept (Decision 1). Changing it back means a workflow step whose
   facts arrive through `env:`.
2. **(decided, owner to review) Names and keeping:** directory `sealed-plan/`, artifact `plan`
   (main's), one day (main's), `if-no-files-found: ignore` in a step with no condition.
3. **(decided, owner to review) `plan-id check-run` reads the run itself** from the GitHub REST
   API with the Apply job's `GITHUB_TOKEN` (Apply will need `actions: read`), instead of main's
   `gh api` shell step writing a file. That token is not counted as one of Apply's credentials
   in request point 4: it is the job's own, read-only, and the check can't be made without it in
   a private repository.
4. **(decided, owner to review) `plan-id open` lays the files over the checkout itself** after
   every check, and makes provider binaries executable; Apply fetches into an empty directory
   outside `tofu/`. Main unpacked over `tofu/` before checking, which is what made extra files
   dangerous.
5. **(decided, owner to review) Only the stopping stage is sealed**, and a file of another stage
   is outside the seal.
6. **(decided, owner to review) Accepted runs:** "started by a merge" is event `push` on `main`
   (the ruleset makes every push to main a merge) and "by hand" is `workflow_dispatch`; nothing
   else, as main.
7. **(decided, owner to review) Forms:** a run number has no leading zero; commits of 40 or 64
   hex digits are accepted; `GITHUB_RUN_ID` and `GITHUB_SHA` are checked even when nothing will
   be applied.
8. **(decided, owner to review) Run page wording:** `Plan ID: \`<id>\``, "To apply it, start
   Setup · Apply with this plan ID. Starting that run is the approval." and "The plan ID holds
   only while main is at <12>, and for one day. After that, run Setup · Plan again." No link to
   `apply.yaml` (main had one, built from `GITHUB_SERVER_URL`; Apply doesn't exist yet). The plan
   ID is not a `GITHUB_OUTPUT` line: nothing reads it.
9. **(decided, owner to review) Record fields:** `run_id`, `head_sha`, `stage`,
   `state_generation`, `modules` in `plan-meta.json`; the outputs of `plan-id open` are `stage`,
   `state-generation`, `modules` (the forms of `plan-run`'s outputs), and of `check-run`, `run`.
