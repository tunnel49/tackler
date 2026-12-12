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

## Change 5a: stage 0 access (`stage-0-access`)

Decisions of design.md marked "(decided, owner to review)":

1. **What stage 0 holds (Decision 2):** only what the access model needs (accounts, pool and
   provider, ring and keys, bucket, Gandi secrets, the two custom roles, the grants). The seed
   project's APIs and the organization baseline (folders, org policies, logs project, billing
   export, contacts, groups) wait for a later change. Alternative: port main's whole stage 0 now.
2. **Inputs (Decision 3):** two maps for key names, `state_keys` (by stage directory) and
   `app_keys` (by App), and the new input `seed_project_number`. Alternatives: one variable per
   key (main's `bootstrap_state_key` style); finding keys by label (a live read in Plan). How the
   inputs reach Plan and Apply is left to request 6.
3. **Members and IDs from inputs (Decision 4):** every grant names its member and object from
   the inputs (`tackler-<k>@<seed>.iam.gserviceaccount.com`, `<kms_key_ring>/cryptoKeys/<name>`,
   `projects/<seed>/secrets/<id>`, …) with `depends_on` on the object, not from `.email`, `.id`
   or `.name`. Alternative: main's references with `mock_resource` defaults in every test.
4. **Grants (Decision 6):** (a) `-ro` keeps listing object names (the bucket-level clause of
   main's condition); alternative: no listing, if `tofu init` with the gcs backend needs none, to
   be checked on a real runner. (b) stage 1's `-ro` loses `outputs/` (main gave it; the request
   names only the last stage). (c) Main's `-rw` grants on the organization, the `units` folder
   and the billing account stay in this stage, as config-driven grants on IDs from inputs,
   though those objects are out of scope.
5. **Configuration (Decision 8):** section name `stages:` (main's `roots:`); an unknown
   identity is refused as well as a read-only one; the refusal is a precondition on
   `terraform_data.config` (the configuration is a file, not a variable; a `check` block would
   only warn).

Settled while building it (no design decision named them):

- **The lock file is committed:** `tofu/0-bootstrap/.terraform.lock.hcl` (a `.gitignore`
  exception for `tofu/*/`), with `h1` hashes for linux and darwin amd64/arm64 and windows amd64
  and `zh` hashes of every release zip of `hashicorp/google` 8.12.0 (the latest when built),
  computed from the builds the OpenTofu registry serves (opentofu/terraform-provider-google's
  release zips, checked against their `SHA256SUMS` and the registry's metadata; they differ
  from HashiCorp's own zips, which is why a lock made from those failed in CI). Main and the
  rebuild ignored lock files until now; Plan seals the lock it uses either way. Alternative:
  keep ignoring it.
- **Input forms beyond the key names:** the key ring must be in the seed project and in
  `location` (`projects/<seed_project>/locations/<location>/keyRings/t49-<6>`); `state_keys`
  and `app_keys` must name exactly the three stages and the four Apps; IDs are digits only,
  without `organizations/` or `folders/`. Validation messages start with the input's name.
  `repo` has no check.
- **The key ring's location comes from `kms_key_ring`** (checked equal to `location`), and
  every grant on a key or the ring uses `kms_key_ring` as given.
- **Refusal messages list every offending entry**, one per line, when there are several.
- **The stage's own mechanics tests** (`tofu/0-bootstrap/tests/inputs.tftest.hcl`,
  `custom-roles.tftest.hcl`) run from `tests/behaviour/stages/own_tests_test.go`, the only Go
  harness with tofu, the plugin cache and the test encryption.

Cut-over items (left in place by this change: its grants are additive, so applying stage 0
removes nothing main granted; for 5c, the bootstrap program, and the owner):

- Main's `-ro` viewer roles from `roots:`: on the seed project (`roles/viewer`,
  `roles/storage.bucketViewer`, `roles/cloudkms.viewer`, `roles/iam.workloadIdentityPoolViewer`,
  `roles/secretmanager.viewer`, `roles/iam.securityReviewer`), the organization
  (`roles/browser`, `roles/iam.securityReviewer`, `roles/orgpolicy.policyViewer`,
  `roles/logging.viewer`, `roles/essentialcontacts.viewer`, `roles/bigquery.metadataViewer`), the `units`
  folder (`resman-ro`'s `roles/browser` and `roles/iam.securityReviewer`, and any other role main
  may have given `resman-ro` there) and the billing account (`roles/billing.viewer`).
- The `-ro` grants for a first state (`objectCreator` on `<stage>/default.tfstate`) and the lock
  (`objectUser` on `<stage>/default.tflock`).
- The `plan` environment's `roles/cloudkms.viewer` on the key ring, its `roles/cloudkms.signer`
  on the read-only App's key and its `roles/secretmanager.secretAccessor` on `gandi-read`.
- Stage 1's `-ro` read of `outputs/`.
- Nothing in stage 0 is adopted yet: its objects exist under main's state
  (`0-bootstrap/default.tfstate`, main's addresses); planning this stage against that state or
  an empty one would propose destroying or re-creating them. Adoption and wiring the inputs are
  request 6.

## Change 5b: Plan refuses adoption (`plan-refuses-adoption`)

Decisions of design.md marked "(decided, owner to review)":

1. **Find `import` blocks in the code before planning, check them against the state (Decision
   1):** Plan reads the stage's code itself and, only when it has `import` blocks, lists the
   state's addresses with `tofu show -json` after `tofu init`; a target not in the state stops
   Plan before `tofu plan`. A stage without `import` blocks makes exactly the calls it made
   before. Alternatives: let `tofu plan` fail (it would read the live object); ask OpenTofu for
   the configuration (`tofu show -json -config` leaves `import` blocks out); close the network.
   **Fallback** if the finder proves fragile: refuse every `import` block, in the state or not
   (no state listing), at the cost of code that keeps its blocks after adoption never being
   planned again.
2. **The block finder (Decision 2):** standard library only, in `internal/stage/imports.go`: the
   regular files directly in `tofu/<stage>/` (`*.tf`, `*.tf.json`, `*.tofu`, `*.tofu.json`,
   OpenTofu's skipped names and `.tofu` precedence), a tokenizer for native syntax (comments,
   strings with templates, heredocs, bracket nesting), `encoding/json` for JSON syntax, and a
   literal address form that is what `tofu show -json` prints.
3. **An `import` block Plan can't check is refused (Decision 3):** a block with `for_each`, or
   whose `to` is not one literal address, stops Plan. Consequence for request 6: adoption code
   that is to stay in a stage after adoption uses one literal block per object. Alternative:
   evaluate `for_each` with `tofu console` against the state.
4. **Apply refuses a plan that imports (Decision 7):** before the comparison and before any write
   access, naming the objects of both plans; the comparison's handling of `importing` stays in
   the code, unreachable. Alternative: leave Apply to the comparison.
5. **No stage-code rule (Decision 8):** whether stage code may hold `import` blocks, and of which
   form, is left to request 6; Plan's refusals are the enforcement.

Also decided with it:

- **A code file the finder can't read stops Plan:** "can't read the code of stage <stage>:
  <file>: <cause>" (an unterminated comment, string, template or heredoc, unbalanced brackets, a
  JSON file that is not one object, or whose `import` is neither an object nor an array of
  objects), before any `gcloud` or `tofu` call. OpenTofu would reject such a file anyway.

Settled while building it (no design decision named them):

- **`module` and `data` in a resource type's place** (`to = module.m`, `to = data.x`) are not
  literal resource addresses, so Plan refuses them as blocks it can't check.
- **A JSON `to` that is not a string** (or a block without `to`) is a block Plan can't check; the
  line given for a JSON block is the line of its file's top-level `"import"` key.
- **The state is read, never printed:** `tofu show -json` of the state gets no output stream,
  like the existing `tofu show -json plan.tfplan`, so "can't read the state of stage <stage>"
  has no cause appended (a cause could carry state values).

## Change 5c: bootstrap minimal access (`bootstrap-minimal-access`)

Decisions of design.md marked "(decided, owner to review)":

1. **A command in the repository, run from a shallow clone (Decision 1):** `cmd/gcp-bootstrap`
   with its logic in `internal/bootstrap` and gcloud through `internal/run`; in Cloud Shell the
   operator signs in to GitHub for the clone only, runs `gh repo clone tunnel49/tackler --
   --depth 1`, signs out, and runs `go run ./cmd/gcp-bootstrap`, with `go.mod`'s toolchain line
   fetching the pinned Go. Alternative: main's single downloaded file with its own gcloud runner.
2. **What it manages (Decision 4):** (a) a sweep: every binding naming `tackler-bootstrap-ro` or
   the `plan` environment on the policies it reads goes, unless it is one of the three wanted
   ones; alternative: main's named `absent` list. (b) The `plan` environment's extra grants
   (key ring listing, signing with the read-only App's key, `gandi-read`) are removed here too,
   though point 7 names only the read-only identity; alternative: leave them to the owner's
   list. (c) Only the first stage's read-only identity; the other two stay on the owner's list
   (below); alternative: sweep all three `-ro` accounts on the bucket and the `units` folder.
3. **One gcloud call per binding (Decision 5):** `add-`/`remove-iam-policy-binding`, additions
   before removals, `--condition=None` on the project, the organization and the bucket,
   `--condition-from-file` for a condition holding a comma; alternative: one `set-iam-policy`
   per policy with its etag.
4. **Left for later (Decision 9):** the rest of main's program (APIs, pool and provider, creating
   the ring, key, bucket, folder and accounts, `-rw`'s grants, org policies, printing the
   repository variables) comes back as a later change; until then the program stops on an
   organization without the kept objects.

Settled while building it (no design decision named them):

- **The clone signs in over HTTPS** (`gh auth login --git-protocol https --web --expiring` in
  docs/bootstrap.md), where main used SSH with `--skip-ssh-key` for an API download: a clone
  over SSH would need a key in Cloud Shell. To check on the first real run that `gh repo clone`
  uses gh's credential there.
- **A missing `tackler-bootstrap-ro`** is the NOT_FOUND of its account's `get-iam-policy` (the
  last read), reported as `service account <email> not found: <gcloud's error>`; a not-found on
  any other policy is a failed read. A key labelled `state-0-bootstrap` found twice stops the
  run as a doubled bucket does ("more than one … found (a, b)").
- **Headings:** a `== <kind> <id>` heading is printed whenever the next change is on another
  object than the line before, so an object with both an addition and a removal gets its
  heading twice (once among the additions, once among the removals).
- **The settings message** says `docs/bootstrap.md reads them with gcloud` (main's said "step
  5" of its own bootstrap.md).

Cut-over items (updated from Change 5a's list):

- **Running the program is itself a cut-over step:** it removes `-ro`'s viewer roles, first-state
  and lock grants and the `plan` environment's ring listing, read-only App signing and
  `gandi-read`, which main's Plan and drift check use; run it only once the rebuild's Plan has
  replaced main's (docs/bootstrap.md). Main's stage 0, applied again, would re-add them.
- **Now handled by the program** (no longer on the owner's list): every grant of
  `tackler-bootstrap-ro` beyond its stage access (the thirteen viewer roles on the seed project,
  the organization and the billing account, its first-state and lock grants) and the `plan`
  environment's three extra grants.
- **Still for the owner:** the first-state and lock grants of `tackler-resman-ro` and
  `tackler-workloads-ro`; `tackler-resman-ro`'s read of `outputs/`; `tackler-resman-ro`'s
  `roles/browser` and `roles/iam.securityReviewer` (and any other role main gave it) on the
  `units` folder; and adopting stage 0's objects (request 6).
