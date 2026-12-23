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
  label resource could be imported. Superseded by change `github-provider-import` (tackler#240),
  which adds import for both resources.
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

Dropped by change `drop-gandi-dns` before it managed anything; DNS comes back in Cloud DNS
(tackler#101). Kept as a record of what was decided.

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

## Change missing-app-blocks-only-its-modules

- **Two keys labelled for one App leave its modules out** at Plan, like no key, rather than
  stopping the plan (the spec asks for "the one key"; Apply stops on a doubled key, but Plan
  can't tell which to use and nothing else is blocked).
- **The access sweep accepts only the new `tacklerKeyLister`** (`cloudkms.cryptoKeys.list` and
  `cloudkms.cryptoKeyVersions.list`): it runs after stage 0's first apply, which makes the role
  with both; a role with only the first now stops it, naming the second.
- **A changed project counts as a module to write at Apply** (`modules=unit`, "Modules that
  need write access at Apply: unit"), as `modules` already lists every top-level module a plan
  changes; the proposal's scenario said `none` and was corrected to match.
- **Plan reads each App key's versions' states unfiltered** (`--format=value(state)`), so a
  version pending import, disabled or destroyed is seen as not enabled.
- **Not decided here** (proposal, Open question): tracking the Apps needed outside the run page,
  as an issue or a published page.

## Change signin-deploy

- **Custom role `tacklerRunDeployer` for `tackler-workloads-rw` on the seed project**
  (design.md, Decision 7), instead of `roles/run.admin`: turning the invoker check off
  (`invoker_iam_disabled`) needs `run.services.setIamPolicy`, which `run.developer` lacks, and
  `run.admin` also covers jobs, worker pools and domain mappings. The role holds
  `run.services.{create,get,list,update,delete,getIamPolicy,setIamPolicy}`,
  `run.operations.{get,list}`, `run.revisions.{get,list}`, `run.configurations.{get,list}`,
  `run.routes.{get,list}` and `run.locations.list`. Google's role reference couldn't be reached
  when it was written; the list is kept to permissions known to be in `run.admin`. It still
  covers every Cloud Run service in the seed project and their IAM (the seed project holds only
  this one; an IAM condition on the service's name can narrow it later). It sits on the project
  because the service doesn't exist before stage 2 makes it.
- **Base image `gcr.io/distroless/static-debian12`**, its linux/amd64 manifest pinned by digest
  in `internal/signinimage/base-image` (Decision 4): CA certificates, time zones, no shell.
  Plan and Apply read it anonymously from gcr.io; a bump changes the digest, so the next Plan
  proposes a new revision. The build keeps the base's `history` entries and adds one, with no time,
  for the program's layer.
- **Untagged pushes** (Decision 6, spec `object-writes`): Apply puts the manifest by its digest
  only, so the repository's images carry no tag; old images stay (no cleanup policy). The push
  is the one `PUT` the object-writes check allows.
- **The registry's address is an argument of `stage.Main`** (not a setting): `""` in the
  command, so the token can only go to `https://<the image's host>`, and an upload address on
  another host is refused.

## Change signin-review-fixes

- **Upstream text only for the signed-in approver** (narrows `upstream-errors`): a visitor
  without a session sees "sign-in isn't available" and a reference (time and a count) to look up
  in the log, not Google's or GitHub's message. The service's own texts (the App isn't set up,
  naming the import workflow) still show.
- **A state stays single-use** (design.md Decision 2): the hashes of used states are kept up to
  10 minutes, rather than relying on GitHub's single-use code alone.
- **At most 5 pages (500) of installed Apps** are read, so the page fits the 60-second write
  limit; the review suggested 20.
- **Failed revocations are tried again until the token's 8 hours are over**, then given up with
  a log line; a secret that now names another App counts as a failure, not as a reason to revoke
  under the new App.

## Change signin-deploy-review-fixes

- **Cloud Run access in two roles** (design.md, Decision 1): `tacklerRunDeployer` (the
  service's own permissions) is granted with an IAM condition limiting it to
  `projects/<seed>/locations/<location>/services/tackler` and the objects under it;
  `tacklerRunLister` (`run.services.list`, `run.locations.list`, `run.operations.get`,
  `run.operations.list`) without one, because Cloud Run checks those on the project, location or
  operation. `run.services.create` was first kept conditioned; stage 2's first Apply showed a
  create isn't allowed through the name condition, so change
  `2026-12-14-cloud-run-create-unconditioned` moved `run.services.create` and
  `run.services.setIamPolicy` (the invoker setting, checked at the create) to `tacklerRunLister`:
  workloads-rw can create a service of any name in the seed project and set its IAM, but update or
  delete only `tackler`; Apply still refuses any other Cloud Run type.
  Then the Apply that created the service couldn't read it back (`run.services.get` denied):
  the condition on the service's name didn't match it, so change
  `2026-12-14-cloud-run-roles-unconditioned` grants `tacklerRunDeployer` without a condition
  too. workloads-rw can act on any Cloud Run service in the seed project, where `tackler` is the
  only one. A condition could come back once Cloud Run's resource name form in conditions is
  confirmed.
- **The callback is checked at Plan**: stage 2 fails when `config/github/apps/signin.json`'s
  callback isn't `https://tackler-<seed number>.<location>.run.app/callback`. The stage tests
  give their copy of the manifest the test inputs' callback (Decision 2).
- **Other Cloud Run types are refused** both by a stage text check and at Apply (Decision 3);
  only a create or update stops Apply, a delete of another type doesn't.
- **`iam.disableCrossProjectServiceAccountUsage` left to Google's default**, which enforces it
  (change `2026-12-14-cross-project-sa-by-google-default`): the first Apply's policy create on the
  organization answered 404. Nothing in stages 0-2 attaches a service account across projects.
- **The sign-in App is created from the service's `/setup` page**, not from loom's App bootstrap
  page (loom PR 165 closed); stage 2 is applied before the App exists (docs/bootstrap.md).

## Change maintenance-blocks

- **The dated comment is the first line of the comment run directly above a block**; more
  comment lines may follow it, and a file's header comment must be set apart by a blank line.
- **A line added inside a block already there is refused**: each run of added lines must be
  whole `import`/`moved`/`removed` blocks with their comments, read on its own.
- **The maintenance track has OpenTofu read each `maintenance.tf`** (`tofu fmt` without writing:
  a syntax error fails, formatting doesn't) and **checks every `maintenance.tf` under `tofu/`**,
  not only the changed ones. The rules and OpenTofu read the files as checked out (on a pull
  request, GitHub's merge of the head into the base); the diff, its line numbers and the listed
  blocks come from git's comparison of the head with the merge base.
- **A pull request that changes no file takes the normal track; one that only removes blocks
  fails the maintenance track** (cleanup deferred); blocks are removed in a normal pull request.
- **A `removed` block can't name one instance of a `for_each`** (OpenTofu 1.13.11 refuses
  `from` with a key): forgetting one label or project alone isn't possible with a block.
- **Spec `stage-plan` is left as it is**: Plan refuses an adoption wherever the `import` is.
- **A forgetting `removed` block keeps OpenTofu's forget notice**: OpenTofu 1.13.11 prints
  "Warning: Resource will be removed from the state" for every `removed` block, also with
  `lifecycle { destroy = false }`. Forgetting an object is an unusual step, so this notice is
  taken as expected; the scenario checks only that "Missing lifecycle from the removed block"
  never shows.
- **The command is `cmd/ci-track`** (logic in `internal/citrack`), and it reads
  `GITHUB_EVENT_NAME`, `BASE_SHA` and `HEAD_SHA`.

## Change sealed-untaint

- **Apply untaints the real state before its new plan** (design.md, Decision 2), once every
  check has passed and stage 2's read credentials are got, instead of planning first against an
  untainted copy and untainting only once the plans agree. The untaint changes only the state, is
  exactly what was approved and can be undone (`tofu taint`), and the alternative would refresh
  every live object twice. Consequence: plans that disagree leave the objects untainted; Apply's
  message and run page say so and ask for a new Plan, which plans against the untainted state
  with no untaint inputs.
- **An earlier stage with changes stops the untaint run** (Decision 4) instead of being sealed
  with a note that the untaint waits: an approver could apply it believing the untaint was in
  it. Apply the earlier stage first (Plan without the untaint inputs), then Plan again with them.

## Change apply-cancels-plan

- **The operator is checked before the Plans are cancelled**: Apply's first job runs
  `require-operator` too, so someone who may start the workflow but isn't an Admin or Maintainer
  cancels nothing. The job `apply` still checks again (a separate job, a separate token).
- **`actions: write` in Apply's first job only**: that job's token may cancel or re-run any
  workflow run of the repository; the job has no environment and no Google sign-in and runs only
  the two commands from the checked-out code. The job `apply` keeps `actions: read`.
- **A refused cancel stops the Apply** (the job `apply` `needs:` the first job): rather than wait
  for a Plan it was meant to stop. A 409 (the Plan finished meanwhile) is not a refusal.
- **Unchanged, GitHub's own rule**: in a concurrency group a newly pending run replaces the one
  already pending. So an Apply waiting behind another Apply is cancelled by GitHub if a Plan
  (such as a push to main) starts meanwhile, as before this change.

## Change apply-records-live-state

- **Apply writes the refreshed state without a separate approval** (design.md, Decision 2): when
  the plans disagree, Apply records the live objects in the state with a refresh-only apply. The
  approver started the run, only live truth is recorded (no live object changes), and the change
  the objects need is shown by the next Plan and applied only with its own plan ID. A separate
  approval would bring back the loop where every Plan seals the same stale plan. Alternative: an
  approved refresh-only mode of Setup · Apply.
- **Only a disagreement records the state**: an `import` in a plan, a moved state generation or
  any earlier failure still writes nothing.
- To check on the next real disagreement: that the refresh-only apply, with stage 2's read
  tokens for the GitHub modules, writes the state and that the next Plan then shows the sign-in
  service's `template` update.

## Change import-declared-state

- **A description is a JSON file per object in the stage's `imports/` directory, paired with
  its `import` block by address** (design.md, Decision 1): `tofu/<n>-<name>/imports/<YYYY-MM-DD>-<name>.json`
  with exactly `to`, `id`, `provider`, `schema_version` and `attributes` (an instance's
  attributes as OpenTofu's state holds them); the block's `id` must be one literal string equal
  to the description's. Rejected: a comment in the block naming the file, a file named after the
  address, one file per stage.
- **A type with any sensitive attribute is refused**: a description is public, so such an
  object (a service account key, a secret version) can't be imported this way. Rejected: leaving
  sensitive attributes out and skipping them at Apply (the description would not be complete).
- **The description gives its `provider`, checked at Apply** against the provider the new plan
  used, rather than resolved from the code by Plan (that would reimplement OpenTofu's provider
  inheritance in a text reader).
- **Plan checks each description against the providers' schema** (Decision 3), offline after
  `tofu init`: the type, its schema version, exactly its attribute names, no sensitive
  attribute. A wrong description never reaches the approver.
- **`plan-id open` checks the descriptions' hashes** (Decision 4) against the record, though the
  commit check already makes the checkout the planned one (defence in depth).
- **`null` and empty are different when a live object is compared with its description**
  (Decision 5), unlike the plan comparison, where `null`, `{}`, `[]` and absent are the same: a
  description must say exactly what OpenTofu will record.
- **Two `import` blocks for one object stop Plan before any call**, as any pairing problem.
- **`stage plan-run` reads every stage's descriptions before its first call**, so a wrong
  description in a stage the run won't reach still stops it.
- **Plan pulls the state (`tofu state pull`) for any stage with `import` blocks**, even when
  every block's object is already in the state, to tell which need a description.
- **The run page says `Changes: untaint and import only`** when a stage has both and no other
  change.
- **The run page and the record list the imports in pairing order**, which is by address.
- **Apply makes no refresh-only record when a live object differs from its description**: it
  writes nothing, so the next Plan still plans the import from the description; only a plain
  disagreement of the plans records the live objects.
- **A sealed import that the new plan makes with another ID stops Apply** ("run Setup · Plan
  again"), as one it doesn't make.
- **An untaint in the same stage is written before Apply's import checks**: Apply untaints
  before its new plan (as `sealed-untaint` decided), so a stop for a live object that differs
  from its description comes after the untaint; the stop says what was untainted and that
  nothing was imported. Accepted rather than moving the untaint after the checks (the untaint is
  part of the approved plan, and the new plan must be made against the untainted state).
- **Apply runs the text checks of import blocks and descriptions on every Apply**, also with no
  sealed import, so a broken pairing in the checkout stops it before any call.

## Change summaries-in-the-log

- **The log copy is rendered from the run page's Markdown, not written beside it** (design.md,
  Decisions 1 and 2): one writer (`internal/runpage`) writes every run page section and its log
  copy, so they can't drift. Tables become one line per row (`Column: value; …`), headings,
  code blocks, code spans and links plain text.
- **The log copy is fenced by `::stop-commands::`** (Decision 3), a random token per copy, so a
  plan line like `::error::` or an App name can't act as a workflow command.
- **The Plan run's log now holds each plan's text**, as the run page already did (OpenTofu's
  plan output, sensitive values masked).
- **Streams** (Decision 4): `stage` and `ci-track` write the copy to standard error,
  `app-import` to standard output (its report was already there, as raw Markdown).
- **Apply's differences are listed twice in the log when the plans disagree**: the run page's
  table rows, then `apply-records-live-state`'s list just above the stop. Kept, as that list
  has its own scenario.

## Change github-provider-import

- **An import of repository settings GitHub doesn't show fails** (design.md, Decision 1):
  with today's Apps (no contents permissions) settings can't be imported, which they don't
  need to be, since the resource never creates anything. Alternative: import the setting as
  null and let Apply's check against the description stop on it.

## Change github-issue-types

- **Taking an issue type out of the configuration deletes nothing** (design.md, Decision 2):
  deleting a type takes it off every issue that has it, so destroy only forgets it, as loom's
  `planning` never deletes one; `enabled = false` turns it off. Alternative: delete it, as
  `github_label` does.
- **An update goes through GraphQL `updateIssueType`** (Decision 1): GitHub's REST API updates a
  type only with a `PUT` of the whole type, which spec `object-writes` forbids. Alternative:
  amend `object-writes` for this one `PUT`.

## Change github-project

- **The project resource never creates or deletes a project** (design.md, Decision 2): it sets
  the title and short description of an existing project named by its number, and taking it
  out of the configuration only forgets it, since the number binds loom's intake and the
  project holds its items, views and history. Alternative: let Tackler create the project.
- **Only title and short description for now**: the Status field's options, views, which
  repositories' issues are on the project, `readme`, `public` and `closed` are later Tasks under
  tackler#168. The built-in workflows stay set by hand (tackler#283; design.md lists them).

## Change project-status-options

- **The Status options are written as one list** (amends `object-writes`, tackler#270; the owner
  allowed it on 2026-12-21): GitHub has no call for one option. Every write names the options
  that stay by their IDs, so items keep their Status.
- **An option the plan didn't show is never removed** (design.md, Decision 2): the apply fails,
  naming it, since removing an option clears the Status of every item that has it. An option the
  plan shows as removed is removed.

## To check on the first real run

- `gcloud storage objects describe --impersonate-service-account` with the federated sign-in
  (fallback: main's `CLOUDSDK_AUTH_ACCESS_TOKEN`).
- From change 1: a stage without state stops; the "matched no objects" text that marks a
  missing state.
- Apply runs without `tofu init` (fallback: change 4's read-only `init`).
- Apply's first job cancels a queued and a running Plan with the job token's `actions: write`
  (the list per status and the cancel's 202).
- Whether a GitHub App token made without naming repositories covers a repository created
  earlier in the same apply; whether GitHub accepts the client ID as the JWT's `iss` and the
  `issue_types` permission name; a saved plan applied with other values for the Gandi
  provider's ephemeral token.
- The bootstrap program: `gh repo clone` using gh's HTTPS credential in Cloud Shell; the field
  names in real gcloud output (`billing accounts get-iam-policy`, `kms keys list`); the
  `--condition` forms.
- Settled: `tofu init` with the gcs backend does list the bucket. The first real Plan after the
  cut-over stopped there, and change `ro-lists-state-bucket` gave the read-only identities
  listing back.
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
- From change `missing-app-blocks-only-its-modules`: that `gcloud kms keys versions list` works
  with only `tacklerKeyLister` on the ring and prints one state per line with
  `--format=value(state)`; that `tofu plan -exclude=module.<name>` of a module the stage doesn't
  have yet (`repos`, `planning`) is accepted (checked with tofu 1.13.11 locally); that applying a
  saved plan made with `-exclude` leaves the module's objects as they are.

- From change `signin-app-secret`: GitHub's documented manifest-conversion answer (`POST /app-manifests/{code}/conversions`:
  the App's id, slug, node_id, client_id, owner, name, description, external_url, html_url,
  created_at, updated_at, permissions, events, installations_count, plus client_secret,
  webhook_secret and pem) holds no `public`, webhook URL, `callback_urls` or `redirect_url`, so
  the import's M3 checks compare those only if GitHub ever sends them and protect nothing today.
  By the owner's decision the sign-in App's key is never used, not even to read the App's
  settings, so the App's settings page is the only place to confirm them after creating it.
  The Secret Manager check and version go through the REST API (gcloud has no permission test
  for a secret); `SECRETMANAGER_API_URL` is unset in the workflow, so Google's address is used.
- From change `signin-deploy`: that Artifact Registry accepts a manifest put by digest with no
  tag (fallback: a tag derived from the digest, a spec change), the blob upload in one `PUT`
  after the `POST`, and `oauth2accesstoken` with the impersonated read-write token; that
  `tacklerRunDeployer` suffices to make the service and set `invoker_iam_disabled`; that the service's address is
  `https://tackler-<seed project number>.europe-north1.run.app`, as the App's callback says; and
  that Apply's build gives Plan's digest on another runner (if not, Apply is refused for a
  difference, which is safe).
- From the follow-up to `signin-deploy`: the image repository waits for stage 0's own grant of
  `roles/artifactregistry.admin`, but IAM can take up to a few minutes to apply; if stage 0's
  first Apply still stops with a permission error on the repository, Plan and Apply stage 0 again.
- From change `signin-deploy-review-fixes`: (done: the create was refused through the
  condition; see `2026-12-14-cloud-run-create-unconditioned` above) also
  that revisions are named under the service, as the condition assumes, and that
  `cpu_idle = false` with no CPU limit set is accepted.
- From change `maintenance-blocks`: that `actions/checkout` with `fetch-depth: 0` on a pull
  request has both the base and the head commit, so `git diff <base>...<head>` finds their merge
  base.
- From change `import-declared-state`: that a state seeded from a description plans with
  `hashicorp/google` as the imported object does (Tackler's provider is shown by a stage test;
  Google's can't be without credentials): a virtual field set on import, or provider data kept
  in `private`, would make Apply refuse for a difference, which is safe. If it does, a
  description must hold those fields as the provider writes them on import.
- From change `github-issue-types`: that an installation token with the organization's "Issue
  types: write" permission may run GraphQL `updateIssueType`, and that GitHub's REST answer
  for an issue type holds `color` and `is_enabled` (its documentation's example leaves them
  out).
- From change `project-status-options`: that GitHub keeps the items' Status for an option sent
  with its ID under a new name, as its GraphQL schema says.
- From change `project-views`: that a view made through REST with `group_by` the issue `Type`
  field is grouped by it on the project's page (GraphQL shows no grouping either way, loom#222);
  and that `updateProjectV2View` takes an empty `filter` as none.
- From change `project-repositories`: that `t49-tackler-tracking`'s installation token, with
  Projects: write and Metadata: read, may run `linkProjectV2ToRepository` and
  `unlinkProjectV2FromRepository`. GitHub doesn't document what they need, and loom links with an
  App that also has Administration: write. Settle it before the stage wiring's first Apply.

## Change allow-ruleset-put

- **A ruleset is updated with `PUT`, by its ID** (amends `object-writes`, tackler#246): GitHub's
  only call that changes a repository ruleset sends it whole. The alternative, deleting and
  creating it again, leaves the branch unprotected between the two calls and changes its ID.
  Every other `PUT` to the GitHub API stays forbidden; an organization ruleset's update is not
  allowed yet.

## Change project-views

- **A view taken out of the configuration is deleted on GitHub** (tackler#273), unlike a project,
  its Status options or an issue type, which are only forgotten: a view holds no items, only how
  they are shown. A new layout or grouping deletes the view and makes it again, as GitHub has no
  call that changes a grouping; its sort order and visible fields, set by hand, are lost with it.

## Change project-repositories

- **A link taken out of the configuration unlinks the repository** (tackler#276): nothing hangs on
  a link, and the project keeps its items. A repository that is already linked is taken as it is,
  without an import.
- **Which repositories' issues are on the project stays with loom's intake** (loom ADR 0013); this
  resource only decides where the project is listed.

## Change remove-access-sweep

- **The access sweep goes without having run** (tackler#277): it set the grants of accounts stage 0
  is about to remove, and no longer found stage 0's key. What it would also have removed, main's
  extra grants to the `plan` environment, is left to tackler#94.

## Change remove-old-stage-accounts

- **Six of main's accounts are deleted** (tackler#280): `tackler-bootstrap-*`, `tackler-resman-*`
  and `tackler-project-factory-*`. Google keeps a deleted service account for 30 days, in which
  it can be restored by its numeric ID; after that it is gone. `tackler-bootstrap-rw`'s owner
  role on the logs project, which it holds as that project's creator and no state records, stays
  there as a deleted member that no one can use.
- **`iac-org-rw` doesn't own the logs project**: it may update the project and read its roles,
  and holds the organization's admin roles for logging, BigQuery and contacts. Changing the
  permissions of that project's custom role `tacklerProjectUpdater` would need another role there.

## Change remove-workloads-accounts

- **Main's last two stage accounts are deleted** (tackler#303): `tackler-workloads-ro` and `-rw`.
  As the six before them, each can be restored by its numeric ID for 30 days, not after. With
  them goes the last access to the old state bucket's objects that names it: `iac-org-rw` still
  reaches them as the seed project's storage admin, for the last step of tackler#176.

## Change old-states-expire

- **The old state files are deleted by Google Cloud on a schedule, not by a run** (tackler#311): a
  file goes 7 days after it was written, and stays restorable as an older version for 30 days
  more. Main's own earlier states, kept as older versions since the cut-over, go the same way.
  Taking the rules out before then stops it.

## Change pull-request-creation-policy

- **Only collaborators can open pull requests on tackler** (tackler#282): loom and temple have
  this from loom's repo-setup already; tackler, public since 2026-12-22, let anyone open one.
- **A new setting is written once even where GitHub has that value already:** Plan reads the state
  only, so it can't know, and Apply's plan has to agree with it.

## Change stage-2-weave-project

- **The project's number stays in Tackler's `config/`** (tackler#287), as the approver's ID does,
  under Tackler's own name for the project, `weave`. tackler#168 asks for the number to be handed
  on to loom's intake as an Actions variable: a later Task.
- **The live project is imported, not created over**: `github_project`'s create would adopt it too,
  but Plan would say "1 to add" for a project that exists.
- **loom's `planning` still sets the same title and description** until the Status options, views
  and links have moved as well. Until then a rename goes in both, or each run sets its own back.

## Change merge-commit-defaults

- **tackler's squash commits take the pull request's description** (tackler#289), as loom's and
  temple's do, instead of the list of commit messages.

## Change weave-status-options-and-views

- **`By type` is replaced once when it is adopted** (tackler#299): GitHub shows Tackler no grouping
  for it, and an import that assumed the configured one would record something nobody saw. The view
  gets a new number, and column or sort settings made by hand are lost.
- **Taking a view out of `config/github/projects.yaml` deletes it**; taking the Status options out
  leaves them on GitHub.
- **loom's `planning` must stop managing the views next**: each of its runs makes `By type` again,
  which Tackler's next Apply would then undo.

## Change repository-rulesets

- **A repository's own ruleset holds only what the organization's doesn't** (tackler#248): its
  required checks, and `deletion` and `update` for `backup/*`. The other rules `loom-main` had
  (pull request, linear history, deletion, force pushes) go when Tackler takes it over; the
  organization's `protected-branches` ruleset, still set by hand, is then the only one holding them.
- **The bypass list stays as loom's repo-setup set it** (operators, for pull requests only), and
  Tackler doesn't show it: Plan's read-only access can't see it. A ruleset Tackler creates has none.
- **A ruleset taken out of the configuration is deleted** on GitHub, as a label is.

## Change let-branches-plan

- **Any branch may sign in as the `plan` environment** (tackler#307), so a pull request's files can
  be planned before the merge. Unreviewed code on a branch can then read every stage's state,
  decrypted; only those who can push a branch to the repository can do that. Alternative: only
  branches of a given name, which anyone who can push could name theirs.

## Change plan-on-branches

- **A sealed plan is kept seven days** (tackler#309), to outlast a review; one day before. It is
  encrypted with the stage's state key. Alternative: any number of days up to GitHub's limit.
- **Plan runs on every push to every branch** (but `main`, since tackler#350), with or without a pull request. Alternative: only
  branches with an open pull request, which a `push` run can't tell without asking GitHub first.

## Change repository-topics

- **Topics are written with a `PUT` of the whole list** (amends `object-writes`, tackler#313):
  GitHub has no call for one topic. The configuration holds them all, so one added by hand is
  taken off by the next Apply that shows it. Decided 2026-12-22.
