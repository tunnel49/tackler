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
