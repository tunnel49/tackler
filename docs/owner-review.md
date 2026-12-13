# Decisions for the owner to review

Choices made without the owner so the rebuild could go on. Each is the most reasonable reading at
the time; any of them can be changed later by a change of its own. Newest last. Remove an entry
once the owner has confirmed or replaced it.

## Reviewed 2026-12-12 (changes 2 to 5c)

The owner went through the choices of changes 2 to 5c. Everything not listed below is accepted
as built, including: Plan has no operator check (anyone with write access may start it);
nothing starts the next Plan after an Apply; the bootstrap program runs from a shallow clone in
Cloud Shell, sweeps every other grant to the identities it manages, removes the `plan`
environment's extra grants, and changes one binding per call; the organization baseline joins
stage 0 later; the read-write identities' organization, folder and billing roles stay in stage
0; stage 1's read-only identity does not read the handed-on values.

Settled in the review, as stories under tunnel49/loom#146 (Infrastructure as code setup):

- **Adoption** (Change 5b stays as built): stage code holds no `import` blocks for objects that
  already exist; Plan keeps stopping on an `import` whose object isn't in the state. Existing
  objects (main's at the cut-over, ones Google or a person creates) come in through an explicit,
  approved adopt mode of Setup · Apply that writes only the state (tackler#48); this replaces
  request 6.
- **A new organization from nothing** (tackler#47): stage 0 creates its own bootstrap objects on
  a first, targeted run with local state (`-target-file`), then moves the state into the new
  bucket; no imports, and created objects carry Tackler's labels. Only after the current
  rebuild has been shown to run.
- **The organization baseline in stage 0** (tackler#49).

## Change stage-0-grants-by-reference

- **The identity pool's principals stay built from `seed_project_number`** (design.md,
  Decision 1): grants refer to stage 0's resources, but the pool's `principalSet://` members are
  not an object a grant names, main built them from the project number too, and spec
  `stage-code` keeps its input. Alternative: take them from the pool's `.name` and drop the input.

## Change stage-0-declares-its-bootstrap

- **The four App keys are in the bootstrap set** (design.md, Decision 2): Plan names every key
  stage 0 takes from the ring and stops when one is missing, so the first run creates them,
  empty (import-only, no version); their grants wait for the first normal Apply. Alternative:
  let Plan go on without App keys (changes to specs `stage-plan` and `stage-apply`).
- **Folder `units` moves into stage 0 now** (Decision 4): the input `units_folder` can't be
  given on a new organization, and OpenTofu needs it even for a targeted plan. It was meant to
  come with the organization baseline (tackler#49).
- **The first run's local state is encrypted with a one-time passphrase** (Decision 7, decided
  in the change that makes the program run stage 0): stage 0 enforces encryption, so an
  unencrypted local state is refused.

## Change bootstrap-runs-stage-0

- **The local state is encrypted with a one-time passphrase, not left unencrypted** (design.md,
  Decisions 6 and 7): the story asked for an unencrypted local state and an `unencrypted`
  fallback for the move, but stage 0 enforces encryption and OpenTofu refuses `unencrypted`
  even as a fallback. The run keeps a random passphrase next to the local state, in
  `~/.tackler-bootstrap/<PROJECT>/` (mode `0700`), until the state is in the bucket under stage
  0's key and read back; then both are deleted. Alternative: weaken stage 0's `enforced`.
- **The access sweep moves behind `gcp-bootstrap access`** (Decision 1): with no argument the
  program now sets up a new organization, the job the docs lead with; the sweep, only useful at
  the cut-over (which waits for adoption, tunnel49/tackler#48), needs the word `access`.
  Alternatives: a separate command, or the sweep staying the default.
- **Two new settings, `REPO_ID` and `OWNER_ID`, read by the operator with `gh api`** before
  `gh auth logout` (Decision 2): stage 0 pins the identity provider to them and the program
  calls no GitHub API.
- **A preview with the state already in the bucket plans nothing** (implementation; Decision 9
  says a preview plans "from step 2"): in that case the run itself plans and applies nothing
  (only the read-back and clean-up are left), and the code copy has no local backend then, so
  the preview says what is left without a plan.

## Change stage-0-hands-on-units

- **Owner to decide: how stage 1 gets the `units` folder's ID.** The recommended option, as
  built: stage 0 hands the ID on through the state bucket, as `outputs/0-bootstrap.json`
  (`{"units_folder":"<id>"}`, nothing secret), and `stage plan 1-resman` stops, saying so, until
  it exists. That widens a rule accepted in the 2026-12-12 review ("stage 1's read-only identity
  does not read the handed-on values"): `tackler-resman-ro` now reads that one object, and
  nothing else under `outputs/`. The other option is main's: a person copies the ID into a
  repository variable after stage 0's first Apply (a manual step; no new grant).
- **`tackler-resman-rw` could overwrite `outputs/0-bootstrap.json`** (design.md, Risks): its
  grant, kept from main, covered all of `outputs/`. Narrowed in change `stage-1-unit-folders`
  to the object stage 1 hands on, `outputs/1-resman.json`.
- **Plan stops when the handed-on object can't be read for any other reason** (scenario "The
  handed-on object can't be read", added during the change): access denied, say, stops the run
  naming the object and the error, as a state that can't be read does, rather than going on to
  OpenTofu.
- **The access sweep keeps `tackler-resman-ro`'s new read** (delta to spec `bootstrap-program`,
  added during the change): `gcp-bootstrap access` runs after stage 0's Apply and removes every
  grant of the three read-only identities it doesn't keep, so it now keeps (and gives, if
  missing) `tackler-resman-ro`'s read of `outputs/0-bootstrap.json`, with stage 0's condition
  character for character, and still removes main's read of all of `outputs/`. Alternative: the
  sweep leaving that grant alone, which would let a wider grant with the same role through.

## Change stage-1-unit-folders

- **A plan never deletes a unit folder** (A7; spec `unit-folders`): unit folders have
  `prevent_destroy`, so taking a unit out of `config/gcp/units.yaml` makes stage 1's plan fail,
  naming the unit. Main would have deleted the folder. Removing a unit is by hand: a person
  deletes the folder and removes it from stage 1's state. Alternative: main's behaviour.
- **`tackler-workloads-ro`'s viewer roles on the unit folders are gone**: main gave it three on
  each unit folder; stage 1 grants no read-only identity anything, since Plan reads nothing
  live. Alternative: keep main's three roles.
- **Stage 1 reads the `units` folder's ID through a data source** (design.md, Decision 1): its
  code reads `outputs/0-bootstrap.json` itself, as main's stage 2 reads `outputs/1-resman.json`.
  Alternative: `stage plan` and `stage apply` read the object and pass the ID in as an input.
- **`tackler-resman-rw` reads `outputs/0-bootstrap.json`** (Decision 2): Apply plans stage 1
  again as `resman-rw`, and that plan reads the object, so narrowing its write to
  `outputs/1-resman.json` keeps this read. It writes only its own object.
- **A test helper module rewrites `units.yaml` inside a test copy** (scenario "A unit taken out
  of the configuration"): stage 1 reads its units with `file()`, not from an input, so the test
  applies `tests/behaviour/stages/1-resman/take-lab-out/` between two runs, which writes the
  temporary copy's `config/gcp/units.yaml` with a `local-exec`. Alternative: the units as
  an input, which the stage command would fill.

## Change github-provider-labels

- **Option A9, not built: a plan that deletes a label could fail unless the deletion is meant**
  (proposal). Without it, a label whose configuration key changes without main's `moved` note
  is deleted and created again, which strips it from every issue; only a comment guards that.
  Alternative: build it, in 9b or a change of its own.
- **No import** (design.md, Decision 4): an `import` of a label fails. Departs from main, whose
  label resource could be imported; adopting waits for the adopt mode (tackler#48).
- **`GITHUB_API_URL` instead of `TACKLER_API_URL`** (Decision 3): the address Actions sets and
  `stage apply` already makes App tokens at, so tokens are made and used at one address.
  Main read a test-only `TACKLER_API_URL`.
- **Delete takes a 404 as done, even for a hidden repository** (scenario "A label already gone
  is deleted without error"): unlike Read, it doesn't read the repository after a 404. The
  label has already left the configuration, so nothing is lost by dropping it from the state;
  a repository the token can't see still fails every plan that reads its other labels.
  Alternative: Delete fails on a hidden repository as Read does.
- **An empty description is sent as `""`**: a label with no `description` is created with
  `"description": ""`, which GitHub returns as `""` too, so the next plan shows no change.
  Alternative: leave the field out of the request.

## Change stage-2-labels

- **The provider is built before the Google sign-in** (design.md, Decision 1): a step after
  install-toolchain runs `cmd/build-provider`, in Plan and in Apply, so no credential is in the
  job while Go modules are fetched. Departs from main, which built after the sign-in.
  Alternative: `stage plan-run` builds it itself, after the sign-in.
- **`owner` is a declared setting from the runner's `GITHUB_REPOSITORY_OWNER`** (Decision 2):
  Plan and Apply give it alike, and it is the owner Apply makes App tokens on. Main passed it
  from the workflow. Alternative: an owner in `config/github/`.
- **A9 is still open**: a plan that deletes a label doesn't fail unless the deletion is meant;
  a rename without its `moved` note deletes and recreates the label, guarded only by
  `labels.yaml`'s comment.
- **No `imports.tf`, existing labels not adopted**: main's import blocks for Loom's labels are
  not brought over; adopting them waits for the adopt mode (tackler#48). Only `tackler:smoke`
  is managed.
- **The committed lock pins the provider's version, with no hashes**: a hash is of one build,
  so a committed one would fail `tofu init` on another; `tofu init` records the build at
  hand's, which the sealed plan carries into Apply.
- **Apply rebuilds the provider and must get the same bytes**: built with `-trimpath
  -buildvcs=false`, so the same commit builds identically whatever the checkout's path or
  state. A different Go toolchain would still differ (install-toolchain pins it).

## Change stage-2-unit-projects

- **Only Tackler's provider is never fetched**: Plan builds it from the checkout as before;
  every other provider stage 2 needs (`hashicorp/google`, `hashicorp/random`) is downloaded from
  the registry at the version and hash its committed lock file names, as stages 0 and 1 do.
  Alternative: carry those providers in the checkout or a mirror so Plan fetches nothing.
- **A missing `outputs/1-resman.json` stops `stage plan 2-workloads`** (design.md, Decision 2):
  before OpenTofu, with stage 2's read-only access, as stage 1's check of stage 0's object
  ("stage 1 has handed nothing on yet …; apply stage 1 first"). The labels part is then not
  planned either. New compared with main. Alternative: plan on, with no projects.
- **A unit not handed on yet is a named warning, not a failure** (Decision 2): it gets no
  projects, and the plan says "stage 1 has not handed on yet: <units>"; the rest of stage 2
  plans and applies. New compared with main. Alternative: fail the plan until stage 1 is
  applied.
- **Main's ID alphabet, through `hashicorp/random`** (Decision 1): `t49-` and six lowercase
  letters or digits from `random_string`, a provider added for it. Alternative: a built-in
  `terraform_data` with `uuid()`, no provider, but hexadecimal characters only, departing from
  main's alphabet; IDs never change, so the choice is hard to undo.
- **Redoing stage 2's state needs the adopt mode (tackler#48)**: the random IDs live only in
  the state, so from the first real project on, a lost or restarted state can't plan the
  projects again without adopting them.
- **Projects are never deleted by a plan**: `prevent_destroy`, as stage 1's unit folders; a
  project taken out of `units.yaml` fails the plan, naming it. Removing one is by hand.

## Change stage-2-dns-records

- **A zone written with nothing after it (`example.net:`) is a zone with no record set**: like
  `example.net: []`, it still gets the marker. Alternative: refuse it, naming the zone.
- **An entry for the marker (`_tackler` TXT) is refused** (design.md, Decision 2), naming zone,
  name and type, rather than merged into the marker or overriding it. New compared with main.
- **Existing records at Gandi are not taken over**: `dns.yaml` says to list only names with no
  records yet, since a record set made over one replaces its values; taking them over waits for
  the adopt mode (tackler#48).
- **The Gandi tokens go into Secret Manager by hand** (`gandi-read`, `gandi-write` in the seed
  project); no change of the rebuild writes them.

## Change stage-0-organization-baseline

- **The alert address is optional for a limited plan and sensitive in plans** (design.md,
  Decision 2): `alert_email` has a null default and the contact refuses a plan without it, so the
  bootstrap's first run needs no address; `stage plan`/`stage apply` still stop without
  `ALERT_EMAIL`. Alternative: a required input, which the bootstrap would then have to be given.
- **The first run turns on the three new seed APIs** (`orgpolicy`, `logging`,
  `essentialcontacts`) with the other seed APIs (Decision 3): "no baseline object in the
  bootstrap set" read as no object, not no API. Alternative: a separate resource outside the set,
  departing from main's addresses.
- **Stricter configuration than main** (Decision 4): a group entry with a member type
  (`user:` …) is refused; `alerts` is the only contact (no literal address in the repository);
  main's `policies.bootstrap` and `policies.google_defaults` import lists are dropped.
- **The sink's writer grant is on the whole logs project**, as on main, not on the bucket
  `audit-logs` (Decision 5).
- **`tackler-bootstrap-rw`'s organization roles are pinned by the specs**
  (`organization-baseline`, "The baseline's grants name no Tackler identity", and
  `stage-access`'s new requirement): narrowing them later needs a spec change.
- **The logs project's APIs gain `disable_dependent_services = false`** (Decision 1; main left it
  unset): an update in place at the cut-over.
- **Known gaps on a new organization** (proposal): the three policies Google sets itself
  (`iam.disableServiceAccountKeyUpload`, `iam.automaticIamGrantsForDefaultServiceAccounts`,
  `storage.uniformBucketLevelAccess`) make stage 0's first full Apply fail until adoption
  (tackler#48) or a bootstrap step; and `foundation` doesn't hold the seed project (main moved it
  in by hand). Both fine at the cut-over, where main's state carries them.
- **Still by hand after this change** (against the rule "nothing live unmanaged"): the seed
  project as a project, the Cloud Identity groups and members, the billing export switch, the
  GitHub Apps and their keys, the Gandi tokens' values, and what isn't taken over yet (today's
  DNS records, Loom's labels).

## Change cutover-takes-over-main

- **O-1, decided by the owner 2026-12-13** (tackler PR 72): stage 0 manages main's organization
  baseline (folder `foundation`, the organization policies, the admin groups' grants, the logs
  project with its APIs, log bucket, sink, sink grant and billing dataset, the essential
  contacts, all twelve seed APIs), at main's addresses, so the cut-over keeps those entries as
  they are. What the rebuild doesn't declare stays in the state for stage 0's first Apply to
  delete; that is only main's six key-name random strings (`random_string.key[*]`), which have no
  live object.
- **O-2 to O-6, accepted by the owner 2026-12-13:** O-2 the grants the rebuild drops stay in the
  state, so stage 0's first Apply removes them and its Plan shows them; O-3 the cut-over never
  creates a Google Cloud object: a missing or doubled key of the seven, or a missing
  `tackler-bootstrap-ro`/`-rw`, stops it; O-4 `outputs/1-resman.json` (main's placeholder) is not
  imported, stage 1's first Apply writes over it; O-5 the cut-over refreshes stage 0 against the
  live objects, and only stage 0 (stages 1 and 2 can't be planned before stage 0's first
  Apply); O-6 the order in `docs/bootstrap.md` ("The cut-over, step by step").
- **The cut-over is a one-off job of the bootstrap program** (design.md Decision 1), on its own
  branch, never merged (after its run `spec-first` becomes `main`, decided 2026-12-13); it replaces the adopt mode of Setup · Apply (tackler#48)
  for main's objects.
- **What `PLAN=1` shows after a run that stopped midway** (design.md, Open Questions): the
  preview reads each stage's state with the stage's encryption alone first; a stage that reads so
  is listed as `already taken over`, with no change lines, and the others are previewed as
  usual. The new preview replaces the recorded one, so the next run follows it. Alternative: no
  preview after a stopped run, only a run.
- **Stages 1 and 2 are not refreshed** (design.md, Risks): if main's states of them hold entries,
  their first Plan compares with main's last-known values.
- **`tackler:smoke`** (a label live at GitHub, in no state) is not imported: stage 2's first
  Apply fails creating it unless it is deleted by hand first, or imported later.
- **The organization baseline outside main's state is imported** (decided 2026-12-13 without the
  owner, task 1.51; design.md Decision 3): main's stage 0 may be only part-applied, or its state
  empty, so the cut-over looks the baseline's objects up live (reads only) and imports each it
  finds; what isn't live stays for stage 0's first Apply. The logs project is found by its label
  `tackler-role=audit-logs`, else as main's `t49-logs` in `foundation`; an imported
  `random_string.logs` is given stage 0's settings in the state, since random's import would
  force a new project ID. Alternative: stop when main's stage 0 state is empty.
- **Folder `weave`**, if live but not in stage 1's state, fails stage 1's first Apply on a
  duplicate name; the cut-over can't see it (it can't plan stage 1). The inventory reads it.

## To check on the first real run

- `gcloud storage objects describe --impersonate-service-account` with the federated sign-in
  (fallback: main's `CLOUDSDK_AUTH_ACCESS_TOKEN`).
- From change 1: a stage without state stops; the "matched no objects" text that marks a
  missing state.
- Apply runs without `tofu init` (fallback: change 4's read-only `init`).
- Whether a GitHub App token made without naming repositories covers a repository created
  earlier in the same apply; whether GitHub accepts the client ID as the JWT's `iss` and the
  `issue_types` permission name; a saved plan applied with other values for the Gandi
  provider's ephemeral token.
- The bootstrap program: `gh repo clone` using gh's HTTPS credential in Cloud Shell; the field
  names in real gcloud output (`billing accounts get-iam-policy`, `kms keys list`); the
  `--condition` forms.
- Whether `tofu init` with the gcs backend needs to list the bucket: the read-only identities
  can't (change `stage-0-grants-by-reference`), so if it does, the first real Plan fails at
  `tofu init` and listing comes back in a change of its own.
- From change `plan-finds-keys-by-label`: that `gcloud kms keys list` works with only
  `cloudkms.cryptoKeys.list` on the ring (fallback: add the missing permission, such as
  `cloudkms.keyRings.get`, to `tacklerKeyLister` in a change of its own; still no key material),
  and that its real `--format=json(name,labels)` output has each key's full `name` and a
  `labels` object.
- Cut-over order (change `bootstrap-cleans-all-read-only`): the rebuild's Plan lists the keys
  with main's `roles/cloudkms.viewer` on the ring until stage 0 is applied; the rebuild's first
  apply of stage 0 creates `tacklerKeyLister` and grants it to the `plan` environment; the
  bootstrap program runs after that (it stops without the role) and removes the viewer role.
- The bootstrap program's new reads in real gcloud output: `iam roles describe` (the fields
  `includedPermissions` and `deleted`), `resource-manager folders list` (`value(name)` as
  `folders/<id>`) and `folders get-iam-policy`; and `--condition=None` on a folder's
  `add-`/`remove-iam-policy-binding`.
- From change `stage-0-declares-its-bootstrap`: that the nine APIs stage 0 turns on are all its
  objects need (a missing one fails with Google's "API not enabled"), and that a run right after
  turning them on may need running again while they spread.
- From change `bootstrap-runs-stage-0`: whether the operator's own access covers everything
  stage 0's bootstrap set creates and the move needs (encrypting with the new state key in
  particular); whether `GOOGLE_BILLING_PROJECT` and `USER_PROJECT_OVERRIDE=true` are needed or
  harmful with user credentials; the real output of `gcloud iam workload-identity-pools
  describe` for a deleted pool (`state: DELETED`) and of `storage objects describe` for a
  missing object (`not found`); that `tofu init -migrate-state -force-copy` moves the local,
  passphrase-encrypted state into the gcs backend under the KMS key with the passphrase as
  fallback, and `tofu state list` with `cmd/stage`'s configuration alone reads it; the
  `gh api … --jq` line in `docs/bootstrap.md`; the download of the release through Cloud Shell's
  network.
- From change `bootstrap-starts-stage-states`: whether `tofu init` with the gcs backend creates
  the default workspace's state by itself, before the apply (possibly unencrypted); the
  read-back with the stage's encryption alone would stop the run then. Also that the operator
  can encrypt with stages 1 and 2's state keys.
- From change `stage-2-dns-records` (the provider is not ours, so stand-ins can't show these;
  main lists the first two as unproven too): that a plan from a state holding record sets,
  refresh off, calls Gandi not at all; that a saved plan applies with the Gandi token given only
  at Apply; that Gandi gives back what was written (quotes around TXT, a trailing dot, letter
  case): if not, Apply's new plan differs from the sealed one and Apply refuses, which is safe,
  and the value is then written as Gandi returns it.
- From change `stage-0-organization-baseline`: that a Plan of stage 0 after the cut-over shows
  only the in-place label changes and `disable_dependent_services` (design.md, Migration Plan);
  that the sink's `writer_identity` has the form the grant accepts; the billing export's Console
  steps in `docs/bootstrap.md`.
- From change `cutover-takes-over-main`, before the cut-over (the mapping's live inventory, read
  only): Q-1 the names fit the rebuild's checks (seed project `t49-<6>`, ring, bucket, keys
  `t49-<6>`, billing account in capitals); Q-2 for each stage whether `default.tfstate` exists,
  its generation, any `default.tflock`, and its `tofu state list` with main's encryption (and
  whether main's Apply left a partial state); Q-3 exactly one key for each of the seven labels;
  Q-4 folder `weave` under `units`, the content of `outputs/1-resman.json`, the label
  `tackler:smoke`, no unit project; Q-5 which of the six `tackler-*` accounts exist; Q-6 pool
  `github` and provider `tackler` (not deleted, mapping and condition); Q-7 the bucket's labels,
  versioning (on: the cut-over stops otherwise), uniform access, public-access prevention,
  location and its policy; Q-8 the IAM policies of the seed project, organization, billing
  account, `units`, `weave`, key ring, the seven keys, `gandi-read`, `gandi-write` and the six
  accounts; Q-9 custom roles `tacklerKeyImporter`, `tacklerImportJobs` present and
  `tacklerKeyLister` absent; Q-10 no operator `orgpolicy.policyAdmin` left, no `repo_env/…:apply`
  member, no other `tackler-role=state` bucket; Q-12 which seed APIs are enabled; Q-13 which of
  main's baseline objects exist; Q-14 the Gandi secrets exist with a version each.
- From change `cutover-takes-over-main`, on the run: the baseline's reads in real gcloud output
  (`projects list --filter=labels.tackler-role=audit-logs`, `logging buckets describe`,
  `logging sinks describe --format=value(writerIdentity)`, `bq show --format=prettyjson <logs>:billing_export` and its
  not-found text (`Not found: Dataset …`, on standard output; and whether bq's first run in Cloud
  Shell asks anything), `org-policies list --format=value(name)`, `essential-contacts list
  --format=json`); the import ID formats in google 8.12.0
  (Q-11): `"<resource> <role> <member>"` for IAM members, with the condition title appended for a
  conditional `google_storage_bucket_iam_member`, and the forms for
  `google_billing_account_iam_member` and `google_kms_key_ring_iam_member` (a wrong one fails the
  preview's rehearsal, naming the address; nothing is written); that `tofu state push` of the
  rewritten state into a local state with the stage's encryption, then `gcloud storage cp`, gives
  an object Plan reads with that encryption alone; that the operator can encrypt with all three
  state keys; that the refresh shows `disable_dependent_services` and the labels only as
  in-place changes; the real `storage objects describe` generation field.
