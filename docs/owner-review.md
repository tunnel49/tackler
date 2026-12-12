# Decisions for the owner to review

Choices made without the owner so the rebuild could go on. Each is the most reasonable reading at
the time; any of them can be changed later by a change of its own. Newest last. Remove an entry
once the owner has confirmed or replaced it.

## Change 2: the Plan run (`2026-12-11-plan-stops-at-first-changed-stage`)

- **State key settings.** Each stage's state key is the repository variable
  `GCP_STATE_KEY_<N>_<NAME>` (full KMS key resource name), passed to the command as
  `STATE_KEY_<N>_<NAME>`. Alternatives: one JSON variable, or short key names plus the key ring.
- **Names.** Subcommand `stage plan-run`; run page headings "Stage to apply", "Not planned",
  "Nothing to apply"; impersonation failure message `can't act as <account>; …`.
- **Nothing starts the next Plan run after Apply.** The run page says the next run plans the
  remaining stages; the owner (or a later Apply change) starts it.
- **Triggers.** By hand, and on a push to `main` (takes effect at the cut-over); not on pushes to
  `spec-first`.
- **No operator check on manual runs.** Main's Plan had `require-operator`; the request didn't ask
  for it, and Plan only reads. Can come back as its own change.
- **`gcloud storage objects describe --impersonate-service-account`** is assumed to work with the
  federated sign-in; untried on a real runner (fallback: main's `CLOUDSDK_AUTH_ACCESS_TOKEN`).

Still open from change 1 (`2026-12-11-plan-one-stage`): a stage without state stops; the saved
plan is named `plan.tfplan`; the "matched no objects" text that marks a missing state.

## Change 3: seal the plan (`seal-the-plan`)

1. **`stage plan-run` seals; there is no `plan-id seal`.** Alternative: main's separate `seal`
   step behind an `if:`. Changing it back means a workflow step whose facts arrive through
   `env:`, and a workflow condition again.
2. **Names and keeping:** directory `sealed-plan/`, artifact `plan` and one day (main's), one
   upload step with no condition and `if-no-files-found: ignore`. Alternative: a condition on
   the step. Touches `plan.yaml` and its workflow test.
3. **`plan-id check-run` reads the run itself** from the REST API with Apply's own
   `GITHUB_TOKEN` (Apply will need `actions: read`). Alternative: main's `gh api` step writing a
   file the command checks. Touches `internal/planid` and the future `apply.yaml`.
4. **`plan-id open` lays the files over the checkout itself**, after every check, and makes
   provider binaries executable; Apply fetches into an empty directory outside `tofu/`.
   Alternative: main's unpacking over `tofu/` before checking. Touches `open` and Apply's wiring.
5. **Only the stopping stage is sealed**; a file of another stage is outside the seal.
   Alternative: seal every planned stage's files. Touches the seal and `open`'s walk.
6. **Accepted runs:** a `push` on `main` (a merge) or `workflow_dispatch` (by hand), as main.
   Alternative: also accept re-runs or other events. Touches `CheckRun`.
7. **Forms:** a run number has no leading zero; commits of 40 or 64 hex digits; `GITHUB_RUN_ID`
   and `GITHUB_SHA` checked even when nothing will be applied. Alternative: check them only when
   sealing. Touches the settings checks of `stage plan-run` and `plan-id`.
8. **Run page wording:** `` Plan ID: `<id>` ``, "To apply it, start Setup · Apply with this plan
   ID. Starting that run is the approval." and "The plan ID holds only while main is at <12>,
   and for one day. After that, run Setup · Plan again."; no link to `apply.yaml` (main had
   one), and the plan ID is not an output. Touches `internal/stage/summary.go` and its tests.
9. **Record fields:** `run_id`, `head_sha`, `stage`, `state_generation`, `modules` in
   `plan-meta.json`; `plan-id open` writes `stage`, `state-generation`, `modules`, and
   `check-run` writes `run`. Alternative: main's record with `refresh` and per-stage maps.
   Touches the seal, `open`'s strict reading and Apply's wiring.

## Change 4: apply verifies the plan (`apply-verifies-the-plan`)

1. **A mismatch on something the code sets has no way out inside Tackler yet.** Plan never reads
   the live objects, so planning again gives the same plan; the message says to set the object
   back by hand (or plan again when a data source changed). Alternative: request 6, an approved
   plan that records the live object. Touches the message in `internal/stage/apply.go`.
2. **The comparison rule:** changed attribute paths must match, not only planned values;
   `null`, `{}`, `[]` and absent are the same; before values never count; the run page names
   top-level attributes only (map keys may carry data). Alternative: compare planned values
   only, or whole objects. Touches `internal/stage/compare.go` and its tests.
3. **(Replaced by change 4b, `apply-credentials-for-stage-2`.) Stage 2 is refused** until its
   module tokens exist. Alternative: apply with `none`
   placeholders, which fails unclearly at the first GitHub object. Touches one check in
   `internal/stage/apply.go`.
4. **No `tofu init` in Apply**; it uses `.terraform/` as `plan-id open` placed it. Fallback if a
   real runner needs `init`: design.md Decision 5's read-only `init`. To check on the first run.
5. **The new plan's text is not shown; `tofu apply`'s output is.** Alternative: show neither,
   only errors. Touches `stage apply`'s calls.
6. **The operator check is a Go command, `require-operator`,** after the toolchain step, reading
   `GITHUB_TRIGGERING_ACTOR` (main: a vendored shell action right after checkout). Plan still
   has no operator check. Touches `apply.yaml` and `internal/operator`.
7. **Names:** `stage apply <stage>`, settings `PLANNED_GENERATION` and `STAGE` (workflow only),
   `fresh.tfplan`, run page headings `## Stage <S>: applied` and `## Stage <S>: not applied`,
   and the messages of design.md Decisions 2, 4, 7 and 9.
8. **Every refusal except a difference writes nothing to the run page**; the `::error::` line
   carries it, as in Plan.

Settled while building it (no design decision named them): actions are named `import`, `move`,
then the action, joined with `+` (`import+update`); a deposed object is listed as
`<address> (deposed <key>)` and an output as `output <name>`; differences list objects by
address, then outputs by name; an address with a backtick goes in a longer code-span fence;
"can't read the state of stage <S>" carries gcloud's first error line (or "its generation is
not a number"); a run page that can't be written is said in the message; `require-operator`
also checks the forms of `GITHUB_REPOSITORY` and `GITHUB_API_URL`, as `plan-id` does, and has
its own small HTTP client rather than sharing `internal/planid`'s.

The follow-up change mints each changed module's App token and the DNS write token for stage
2, gives every other module read access for the new plan, revokes them when the run ends, and
removes "Stage 2 is not applied yet".

## Change 4b: apply credentials for stage 2 (`apply-credentials-for-stage-2`)

1. **Write access only after the plans agree.** Changed modules plan with read tokens; write
   tokens and `gandi-write` exist only from "agree" to the end of the run. Alternative: main's
   order, write tokens before the new plan. Touches the order in `internal/stage/apply.go`.
2. **The write set comes from the approved plan itself** (`stage.WriteSet` of `tofu show -json
   plan.tfplan`), not from `plan-id open`'s `modules` passed as a setting; the two are equal by
   construction. Alternative: pass `modules` through `env:`. Touches `apply.go` and `apply.yaml`.
3. **`stage apply` obtains every credential**; main's `mint-app-token`,
   `mint-read-only-tokens`, `fetch-gandi-token` and `revoke-app-tokens` actions are not carried
   over. Alternative: workflow steps behind `if:`. Touches `apply.yaml`, `internal/stage`.
4. **Planning's read token is narrowed** to the read half of its App (`issue_types`,
   `organization_projects`, `metadata`: read), as main's `mint-read-only-tokens`, against main's
   design table ("readonly App unnarrowed"). Alternative: an un-narrowed readonly token for
   `planning`. Touches one row of `stage.Credentialed`.
5. **Keys, signing and the Gandi secrets use the job's own sign-in**, not the `-rw` account;
   the grants go to the approved `apply` principal set, as on main. Alternative: impersonate
   the `-rw` account for them. Touches `internal/stage/credentials.go` and stage 0's grants.
6. **The highest enabled key version signs**; no `<MODULE>_KEY_VERSION` variables (main's,
   default 1). Alternative: main's variables. Touches `internal/apptoken/kms.go` and settings.
7. **All four Apps' manifests and client IDs are required** for any stage 2 apply, read from
   `config/github/apps/` in the checkout, even for unchanged modules. Alternative: check only
   the Apps a run uses. Touches the stage 2 config check.
8. **Names:** setting `KEYRING` (main's), package `internal/apptoken`, run page heading `## Stage
   2-workloads: write access` with `Write access:` and `Read access only:`, and the stop
   messages and the warning of design.md Decisions 8 and 9.
9. **Tokens of a cancelled run are not revoked**; they expire within the hour. Alternative:
   catch SIGTERM and revoke. Touches `stage apply`'s exit paths.

Still open from main, for the first real run: whether a token made without naming repositories
covers a repository created earlier in the same apply; whether GitHub accepts the client ID as
the JWT's `iss` and the `issue_types` permission name; a saved plan applied with other values
for the Gandi provider's ephemeral token.

Settled while building it (design.md left them open): causes added to the fixed list, "the keys
of <ring> can't be listed" (the key listing fails), "no enabled version of the key labelled
tackler-role=app-<role>", "GitHub can't be reached for <App>" and "GitHub answered <status>
without a token for <App>"; a token GitHub gives with other permissions is revoked at once and,
if that fails, warned about like any other; a write access section that can't be written stops
before anything is applied ("nothing was applied to stage 2-workloads: the run page can't be
written: …"); a Gandi secret that is empty counts as unreadable; the settings messages
`KEYRING must be projects/<project>/locations/<location>/keyRings/<ring>`, `GITHUB_REPOSITORY_OWNER
is not a GitHub login: …`, and for the Apps' config `<path> can't be read`, `<path> is not the
App manifest of <App>` and `<path> does not hold a client ID`; a manifest with an `admin`
permission is refused; the signing input and signature files live in a fresh directory under
the system's temporary directory (never under the working directory).
