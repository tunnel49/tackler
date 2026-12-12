# Design

## Context

What exists on this branch (motivation: proposal.md, Why):
- `stage plan <stage>` and `stage plan-run` (`cmd/stage`, `internal/stage`): plan against the
  state only (`-refresh=false`, `-lock=false`) as each stage's `-ro` account by impersonation
  from the job's single sign-in (`gcloud auth print-access-token
  --impersonate-service-account=<ro>`), with `TofuEnvironment` (drops `GOOGLE_*`, `CLOUDSDK_*`,
  `ACTIONS_ID_TOKEN_REQUEST_*`, `TF_CLI_ARGS*`, `TF_VAR_token_*`, `GANDI_*`, `GITHUB_TOKEN`,
  `GH_TOKEN`, `STATE_KEY*`; sets the token, the enforced `TF_ENCRYPTION`, and `none` for the
  module and Gandi tokens). The run seals the stopping stage into `sealed-plan/` and shows the
  plan ID.
- `plan-id check-run` and `plan-id open <dir>` (`internal/planid`): Apply's first two checks;
  `open` lays `plan.tfplan`, `.terraform.lock.hcl` and `.terraform/**` over `tofu/<stage>/` and
  writes `stage`, `state-generation`, `modules` to `GITHUB_OUTPUT`.
- Test support: `fakecli` (stateless fake `gcloud`/`tofu`, argv and `Rule.Dir` matching,
  `Answer.Files`), `clitest` (`Options.Prepare`), `githubapi` (workflow runs only).
- No `apply.yaml`, no operator check, nothing that applies.

What main does (read on `origin/main`; names kept unless said otherwise): `apply.yaml` ("Setup ·
Apply", input `plan`, environment `apply`, concurrency `tackler-state`, permissions `contents:
read`, `actions: read`, `id-token: write`) runs the vendored `require-operator` shell action
right after checkout, checks and opens the plan, signs in with `google-github-actions/auth`
(provider only, no service account), then per root `cmd/root apply`: impersonates
`tackler-<name>-rw`, compares the state object's generation with `PLANNED_GENERATION` ("state
changed … run the workflow again"), and runs `tofu apply plan.tfplan`, failing with "apply
failed: see this step's log; the state records what was done". Before that, a refresh-only drift
check per root stops on any drift and points at Plan's "undo them"/"keep them" (not carried
over). Google gives `-rw` only to the approver's own first attempt of `apply.yaml` (the
`approved` attribute, main's stage 0).

## Goals / Non-Goals

**Goals:**
- Every decision of an Apply run (who may run it, which stage, whether the state is the planned
  one, whether the plans agree, what is shown) is in a command that behaviour tests reach;
  `apply.yaml` only runs commands in a fixed order, with no `if:`.
- The comparison ignores what neither plan changes (issue 35) and never prints a value.
- Unit tests pin the mechanics listed in Decision 12.

**Non-Goals:**
- Stage 2's module tokens and their revocation (request point 8): a later change; stage 2 is
  refused for now (Decision 9).
- Recording a change made outside Tackler in the state (deferred request 6).
- The `approved` mapping and the `-rw` grants (stage 0's code, not on this branch).
- Starting the next Plan run after an apply (still by hand; change 2's owner-review entry).

## Decisions

### 1. `stage apply <stage>`, told the stage and generation by `plan-id open`

**Chosen:** a subcommand of `stage` (main had `cmd/root apply`), taking the stage as its one
argument. The workflow passes `plan-id open`'s outputs to it through `env:` (`STAGE` →
`"$STAGE"` as the argument, `state-generation` → `PLANNED_GENERATION`, main's setting name).
Those outputs were designed for this (change 3, Open Question 9); `open` has already checked
that the stage is one of the three and the generation is digits, and `stage apply` checks them
again (Decision 3). No `if:` decides anything: an output passed as data is not a condition.

**Alternatives rejected:**
- `stage apply` reopening the fetched directory itself (calling `planid.Open`): would make the
  Google sign-in come before the seal check, or would need the command to sign in itself; the
  request says the files are checked before any credential is taken.
- `plan-id open` also writing the record into `tofu/<stage>/`: changes `plan-id`'s "nothing else
  is placed" for no gain.

### 2. The read-write account by impersonation, as main does

The job signs in once with `google-github-actions/auth` and `workload_identity_provider` only
(environment `apply`), after `plan-id open`. For stage `<n>-<name>`, `<rw>` =
`tackler-<name>-rw@<SEED_PROJECT>.iam.gserviceaccount.com`. Google lets the job's identity
impersonate `<rw>` only when the run is the approver's own first attempt of `apply.yaml` (main's
stage 0); any other run's impersonation is refused, and the command stops:
`can't act as <rw>: only the approver's own first attempt of Setup · Apply may act as it (a re-run, or a run someone else started, gets nothing)`.
That is the "stops saying so" of request point 2: the command can't tell the causes apart, and
the message names the one rule. Every `gcloud` call names `<rw>` with
`--impersonate-service-account=`; OpenTofu gets only the `<rw>` token (`TofuEnvironment`,
unchanged), so it holds no other Google credential. No `-ro` account is used in Apply.

### 3. Settings

| Setting | Form | Source in `apply.yaml` |
|---|---|---|
| `SEED_PROJECT`, `STATE_BUCKET` | as `stage-plan` | `vars.GCP_SEED_PROJECT`, `vars.GCP_STATE_BUCKET` |
| `STATE_KEY_<N>_<NAME>` of the stage only | as `stage-plan`'s `STATE_KEY` | `vars.GCP_STATE_KEY_*` (all three, as Plan) |
| `PLANNED_GENERATION` | `^[0-9]+$` | `steps.open.outputs.state-generation` |
| `GITHUB_STEP_SUMMARY` | set | the runner |

Order before any external call: arguments (exit 2); stage form and directory (`unknown stage`);
settings, every problem in one message; stage 2 refusal (Decision 9); `tofu/<stage>/plan.tfplan`
present (`no approved plan for stage <S> in tofu/<S>/; plan-id open places it`). A stale
`tofu/<S>/fresh.tfplan` is removed as soon as the stage is known, and on every stop. The same
`STATE_KEY*` stripping as `plan-run` applies to `gcloud` and `tofu` environments.

### 4. Calls, in order

For stage `S` with `<rw>`, bucket `B`, all `tofu` calls in `tofu/S/` with `TofuEnvironment(env,
token, key)`:

1. `gcloud auth print-access-token --impersonate-service-account=<rw>`; non-zero or empty →
   Decision 2's stop. Printed at once as `::add-mask::<token>`.
2. `gcloud storage objects describe gs://B/S/default.tfstate --format=value(generation) --impersonate-service-account=<rw>`.
   `matched no objects` → `stage S has no state: Apply can't tell whether it is the planned one; run Setup · Plan again`;
   other failure or not digits → `can't read the state of stage S`; ≠ `PLANNED_GENERATION` →
   `the state of stage S has changed since it was planned (generation <now>, planned at <then>): run Setup · Plan again`.
3. `tofu show -json plan.tfplan` (the approved plan; stdout captured, never echoed).
4. `tofu plan -input=false -no-color -detailed-exitcode -out=fresh.tfplan`: refresh on, lock on
   (OpenTofu's defaults; no `-refresh`, `-lock` or `-target` argument). Stdout captured and
   discarded (Decision 7); stderr passed through. 0 → the new plan has no changes; 2 → changes;
   else `tofu plan failed for stage S`.
5. Only on 2: `tofu show -json fresh.tfplan`. On 0 the new plan is taken as changing nothing.
6. Compare (Decision 6). Differ → run page section, stop (Decision 7), remove `fresh.tfplan`.
7. `tofu apply -input=false -no-color fresh.tfplan`, stdout and stderr passed through; it takes
   OpenTofu's lock in the bucket and writes the state there, after a failed apply too. Non-zero →
   `tofu apply failed for stage S; the state records what was done (see this step's log). Run Setup · Plan again to see what is left.`
8. Append the "applied" section; remove `fresh.tfplan`.

Show failing or printing non-JSON → `can't read the plan of stage S`.

### 5. The sealed providers: no `tofu init`

`plan-id open` placed `.terraform/` (providers, modules, and the backend settings Plan's `init`
recorded) and the lock as Plan left them. Apply runs `plan`, `show` and `apply` on them directly,
so no provider is fetched again and the binaries are those whose hashes are in the plan ID;
OpenTofu checks them against the lock before planning. `init` is not run: it could reach the
registry, and it would rewrite `.terraform/`. Fallback if OpenTofu insists on `init` on a real
runner: `tofu init -input=false -lockfile=readonly -get=false -plugin-dir=.terraform/providers
-backend-config=bucket=B -backend-config=prefix=S` (owner to check on the first run, Open
Questions 4).

### 6. The comparison

Input: the `tofu show -json` documents of both plans (`resource_changes`, `output_changes`).
Ignored entirely: `prior_state`, `resource_drift`, `relevant_attributes`, `planned_values`,
`configuration`, and data sources (`mode: data`).

**A change** is a `resource_changes` entry (key: `address`, plus `deposed` when set) whose
`change.actions` is not `["no-op"]` or `["read"]`, or that has `change.importing` or
`previous_address` (an import or a move with no other action). For each change, its
**description** is: `actions` (exact list, so `["delete","create"]` ≠ `["create","delete"]`),
`importing.id`, `previous_address`, and its **changed attributes**.

**Changed attributes:** flatten `change.before` and `change.after` into leaf paths (object keys
and list indexes, `/`-joined internally); a `null`, an empty object `{}` and an empty list `[]`
contribute no leaf, so they are the same as an absent attribute. Overlay `change.after_unknown`:
a `true` at a path makes that path one leaf with the marker "unknown", hiding `after`'s leaves
below it. A path is changed when its leaf differs between before and after (present against
absent included) or is unknown in after. For a create, `before` is null, so every after leaf is
changed; for a delete, `after` is null.

**Agree** when: the same set of change keys; for each, the same actions, import ID and previous
address, the same set of changed paths, and at each changed path the same after value
(JSON-equal) or both unknown. **Outputs:** entries of `output_changes` whose actions are not
`["no-op"]`: same names, same actions, same after value (same leaf rule, `after_unknown`
included). Sensitive values are compared like any other, never shown.

Why the set of changed paths and not only the after values: an outside change to something the
code sets, on an object both plans update for another reason, leaves the after values equal but
adds a changed path to the new plan (the code puts the attribute back); the approver did not see
that, so it stops (request point 5, "in either direction"). Why before values don't count: they
are what the object looked like, which the request says does not matter.

**Issue 35's case**, state `labels` absent, live `labels = {}`, code doesn't set it: the sealed
plan has neither before nor after leaves under `labels`; the new plan has `{}` before and after,
which contribute no leaves either; no changed path, nothing compared. An etag or update time
that changed live but that neither plan changes has equal before and after within each plan, so
it isn't a changed path; if a provider marks it unknown on update, it is unknown in both.

What is reported per differing entry: the address (or `output <name>`), the approved plan's
actions and the new plan's actions (`create`, `update`, `delete`, `replace` for either order,
`import`, `move`, `forget`, joined with `+` when several, or `none`), and the **top-level
attribute names** of the differing paths (first path segment only, so map keys, which may carry
data, are never shown). Never a value.

**Alternatives rejected:** comparing whole `after` objects (an etag in a changed object's after
would stop the run: main's noise again); comparing only actions (a different planned value, for
example from a data source that changed since Plan, would pass); treating `{}` as different from
absent (issue 35).

### 7. What is shown

- On a difference, `GITHUB_STEP_SUMMARY` gets:

  ```text
  ## Stage 1-resman: not applied

  Apply planned again against the live objects, and that plan proposes other changes than the
  plan you approved. Nothing was written.

  | Object | Approved plan | New plan | Attributes that differ |
  |---|---|---|---|
  | `google_folder.units` | update | replace | |
  | `google_folder.weave` | none | update | `labels` |
  ```

  then the "what next" paragraph. Addresses are put in code spans with `|` and backticks escaped.
- The `::error::` message: `nothing was applied to stage S: the live objects need other changes than the plan you approved (listed on the run page). If a data source or the code it reads changed, run Setup · Plan again. If the objects were changed outside Tackler, set them back to what the approved plan expects and start Setup · Apply again with the same plan ID.`
  It names no option that doesn't exist (main's "undo them", "keep them").
- The new plan's own text is never shown: it would print the very values that differ. Its
  stderr (OpenTofu's diagnostics) is passed through, since a failing plan must say why.
- When the plans agree, `tofu apply`'s output is passed through as OpenTofu writes it: it
  describes the changes the approver already read.
- On success: `## Stage S: applied` and the line
  `Apply's own plan of the live objects proposed the same changes as the approved plan, and was applied.`
- Every other stop writes nothing to the run page (as Plan): the annotation is the message.

### 8. Locking and concurrency

`apply.yaml` and `plan.yaml` share `concurrency: group: tackler-state, cancel-in-progress:
false`, so a Plan and an Apply never run at once. Inside Apply, `tofu plan` and `tofu apply`
keep OpenTofu's default lock (the `-rw` account may write the lock object), and
`TofuEnvironment` drops `TF_CLI_ARGS*`, so nothing can add `-lock=false`. OpenTofu also refuses
to apply a saved plan whose state changed after it was made.

### 9. Stage 2 is refused for now (decided, owner to review)

Stage 2's new plan reads every module's live objects through GitHub and Gandi, so it needs read
tokens for every module, and write tokens for the changed ones; none exist yet. With the `none`
placeholders the new plan would fail at the first GitHub resource with a provider error, which
says nothing useful, or (worse) succeed only while the stage holds no GitHub objects. So
`stage apply 2-workloads` stops before any call:
`stage 2-workloads can't be applied yet: Apply doesn't get the GitHub and Gandi access that stage needs (a later change)`.
The check is one comparison on the stage name in `internal/stage`, removed by the follow-up
change. Plan still plans and seals stage 2.

### 10. `require-operator`

`cmd/require-operator` (thin) → `internal/operator`. Usage `usage: require-operator`, exit 2.
Settings: `GITHUB_TRIGGERING_ACTOR` (set by Actions in every job: the person who started this
attempt, so a re-run checks the re-runner, as main's `github.triggering_actor`),
`GITHUB_REPOSITORY`, `GITHUB_API_URL`, `GITHUB_TOKEN` (from `${{ github.token }}` in the step's
`env:`). A login not matching `^[A-Za-z0-9](?:[A-Za-z0-9-]{0,38})$` (bots, `[bot]`) is role
`none` without a request. Then exactly one request, same client rules as `plan-id check-run`
(headers, 30-second timeout, no redirect):
`GET <api>/repos/<repo>/collaborators/<login>/permission` → `role_name`. `admin` or `maintain`
→ exit 0, `<login> is an operator of <repo> (role <role>)` on stdout. 404 → role `none`. Other
status, non-JSON, or no `role_name` → `can't read the role of <login> on <repo> (<cause>)`.
Refusal: `<login> is not an operator of <repo> (role: <role>; needs admin or maintain). Stopping before anything else runs.`
(`.permission` is not used: it maps maintain to write.) The login is quoted when it doesn't match
the form, so it can't start a workflow command. The HTTP GET helper may be shared with
`internal/planid` (implementer's choice; refactor only under green tests).

Why a command and not main's vendored shell action: the owner's rule that refusals are reached
by behaviour tests. The job token needs only metadata read, which every job token has.

### 11. Workflow `apply.yaml`

```yaml
name: "Setup · Apply"
run-name: "Apply ${{ inputs.plan }}"
on:
  workflow_dispatch:
    inputs:
      plan: {description: Plan ID (from the Setup · Plan run's page), type: string, required: true}
permissions:
  contents: read
concurrency:
  group: tackler-state
  cancel-in-progress: false
jobs:
  apply:
    runs-on: ubuntu-latest
    timeout-minutes: 30
    environment: apply
    permissions: {contents: read, actions: read, id-token: write}
    steps:
      - checkout (pinned, persist-credentials: false)
      - ./.github/actions/install-toolchain
      - name: Require an operator (Admin or Maintain)
        env: {GITHUB_TOKEN: ${{ github.token }}}
        run: go run ./cmd/require-operator
      - name: Check the plan run
        id: run
        env: {PLAN_ID: ${{ inputs.plan }}, GITHUB_TOKEN: ${{ github.token }}}
        run: go run ./cmd/plan-id check-run
      - uses: actions/download-artifact@<commit> # <version>, checked against its releases
        with: {name: plan, path: ${{ runner.temp }}/plan, run-id: ${{ steps.run.outputs.run }}, github-token: ${{ github.token }}}
      - name: Open the sealed plan
        id: open
        env: {PLAN_ID: ${{ inputs.plan }}}
        run: go run ./cmd/plan-id open "$RUNNER_TEMP/plan"
      - name: Sign in to Google Cloud (environment apply)
        uses: google-github-actions/auth@<pinned as plan.yaml>
        with: {workload_identity_provider: ${{ vars.GCP_WIF_PROVIDER }}}
      - name: Apply the stage, if the live objects still match the plan
        env:
          SEED_PROJECT, STATE_BUCKET, STATE_KEY_0_BOOTSTRAP, STATE_KEY_1_RESMAN,
          STATE_KEY_2_WORKLOADS: from vars, exactly as plan.yaml
          STAGE: ${{ steps.open.outputs.stage }}
          PLANNED_GENERATION: ${{ steps.open.outputs.state-generation }}
        run: go run ./cmd/stage apply "$STAGE"
```

Written in block style in the file (the test reader reads block style only). The run-name shows
the typed plan ID in the run list; it is display only, never run. The operator check comes after
the toolchain (it is a Go command), before any step that fetches, checks a plan or signs in. The
toolchain step holds no credential. A step fails the job by its exit code; later steps don't run
(GitHub's default), which is what stops the run, not a condition.

### 12. Test support and mechanics covered by unit tests

Test support (test code, standard library only, own unit tests):
- `githubapi`: `SetRole(repo, login, role)` serves
  `GET /repos/{owner}/{repo}/collaborators/{login}/permission` as
  `{"permission": …, "role_name": <role>}`; unknown login → 404; recorded like every request.
- `internal/testsupport/tofuplan` (new): builds `tofu show -json` documents for the fake `tofu`:
  `Plan{Changes: []Change{{Address, Actions, Before, After, AfterUnknown, Importing,
  PreviousAddress}}, Outputs: map[string]Output{…}}.JSON()`, with `format_version` and the field
  names OpenTofu uses. Behaviour tests use it to make "the approved plan" and "the new plan"
  answer `tofu show -json plan.tfplan` and `tofu show -json fresh.tfplan`.
- Workflow tests: the line reader in `tests/behaviour/workflows/plan_test.go` is moved to a
  shared helper file taking the workflow's name, unchanged otherwise, so `apply_test.go` reuses it.

Behaviour tests see "with whose access" as `plan-run`'s do: the fake `gcloud` gives a token only
for `<rw>` (`ya29.token-rw`), and every `tofu` call must carry it.

Unit tests (red first, in the task of the scenario they serve):
- `internal/stage`: the exact calls of Decision 4 and their order; no `init`; no `-refresh*`,
  `-lock*` or `-target` argument; stale and leftover `fresh.tfplan` removed; the settings order of
  Decision 3; the messages; the run page sections and table escaping.
- The comparison (`internal/stage`, exported for tests, for example `ComparePlans(approved, new
  []byte) ([]Difference, error)`): flattening and the empty/null/absent rule; `after_unknown`
  overlay; the changed-path rule; create, update, delete, both replace orders, import, move,
  forget, deposed; data sources and no-op ignored; outputs; top-level names only in reports;
  malformed JSON.
- `internal/operator`: login form, the request (path, headers, no redirect, timeout), 404 and
  other statuses, `role_name` mapping, messages.

## Risks / Trade-offs

- [A change made outside Tackler to something the code sets can't be cleared by planning again,
  since Plan reads only the state] → the message says to set the object back (then the plans
  agree) and start Apply again with the same plan ID; recording the live object is request 6.
  Until then such a mismatch is a dead end in Tackler itself: owner to review (Open Questions 1).
- [The state could change between the generation check and the new plan] → the concurrency group
  keeps Tackler's own runs out; an outside writer would also need `-rw`. OpenTofu refuses to
  apply a plan whose state changed after it was made.
- [Leaf-path comparison of lists: a list reordered live shows as changed paths] → only if a plan
  changes them; then it stops, the safe direction.
- [Treating `null`, `{}` and `[]` as absent hides a change between them] → providers treat them
  alike for the attributes Tackler sets; a real change would also change a leaf.
- [OpenTofu's stderr during the new plan can quote a value in a diagnostic] → passed through so a
  failure can be understood; the comparison itself never prints one.
- [`tofu apply`'s output shows IDs and output values] → those of the approved changes only.
- [A pending Apply in the shared concurrency group is replaced by a newer pending Plan] → as main:
  GitHub keeps one pending run per group; start Apply again.
- [Stage 2 can't be applied until the follow-up change] → Plan still stops at stage 2 when it has
  changes; nothing applies stage 2 by accident.

## Migration Plan

Nothing live changes on this branch: `apply.yaml` runs only on `main` once merged at the
cut-over, and without stage 0's `-rw` grants every run stops at "can't act as". Rollback: delete
`apply.yaml`; the commands are inert without it.

## Open Questions

None blocks this change; each was decided so the rebuild could go on overnight, and each is to be
appended to docs/owner-review.md under "Change 4" (tasks.md, last group).

1. **(decided, owner to review) A mismatch on something the code sets has no way out inside
   Tackler yet.** Plan never reads live objects, so planning again gives the same plan. Advice in
   the message: set the object back by hand, or plan again when a data source changed. Request 6
   (an approved live plan) is the real way out.
2. **(decided, owner to review) The comparison rule** (Decision 6): changed paths must match too,
   not only planned values; `null`, `{}`, `[]` and absent are the same; before values never count;
   reports name top-level attributes only (map keys may carry data).
3. **(decided, owner to review) Stage 2 is refused** until module tokens exist (Decision 9).
   Alternative: apply with `none` placeholders, which fails unclearly at the first GitHub object.
4. **(decided, owner to review) No `tofu init` in Apply** (Decision 5); fallback given there, to
   be confirmed on the first real run.
5. **(decided, owner to review) The new plan's text is not shown; `tofu apply`'s output is**
   (Decision 7). Alternative: show neither, only errors.
6. **(decided, owner to review) The operator check is a Go command, `require-operator`,** after the
   toolchain step, reading `GITHUB_TRIGGERING_ACTOR` (main: vendored shell action right after
   checkout, `github.triggering_actor`). Plan still has no operator check (change 2's entry).
7. **(decided, owner to review) Names:** `stage apply <stage>`, settings `PLANNED_GENERATION` and
   `STAGE` (workflow only), `fresh.tfplan`, run page headings `## Stage <S>: applied` and
   `## Stage <S>: not applied`, messages in Decisions 2, 4, 7 and 9.
8. **(decided, owner to review) Every Apply refusal except a difference writes nothing to the run
   page**; the `::error::` annotation carries it, as in Plan.
