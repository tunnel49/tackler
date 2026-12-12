# Design

## Context

See proposal.md, Why. Spec-first has no bootstrap program. Main's (`git show
origin/main:cmd/gcp-bootstrap/main.go`, tested in `tests/behaviour/gcp-bootstrap/`, run as in
main's `docs/bootstrap.md` step 5) is one standard-library file, downloaded into Cloud Shell and
run with `go run`. It is declarative: it reads what exists, compares it with an end state written
as data, prints each difference (`+` create, `~` update, `-` remove), and makes it, or with
`PLAN=1` only prints it. Its end state covers the seed project's APIs, the identity pool and
provider, the ring and stage 0's state key, the bucket, folder `units`, stage 0's two accounts,
their roles (from `roots:`, including the thirteen `-ro` viewer roles), and two org policies. For
access it adds named bindings and removes a few named ones (`absent`); it never removes a binding
it doesn't name.

Change 5a's stage 0 (`openspec/specs/stage-access`, `tofu/0-bootstrap/access.tf`) is the
access the bootstrap program must converge to for its part. Its grants are additive, so main's
extra grants survive any apply of it (docs/owner-review.md, Change 5a, cut-over items).

On spec-first, Go tools are standard library only, external commands go through
`internal/run`, and command tests run the built binary with `internal/testsupport/clitest`
against the fake `gcloud` of `internal/testsupport/fakecli` (PATH holds only the fake; an
unscripted call exits 99 and is recorded).

## Goals / Non-Goals

**Goals:**
- The smallest bootstrap program that delivers point 7: the access of `tackler-bootstrap-ro`
  and the `plan` environment, a run and a preview, in main's style (declarative, idempotent,
  prints each change, stops rather than guess).
- Behaviour tests against the fake `gcloud`, with an organization "set up from main" as a fixture.

**Non-Goals:**
- Creating anything. The rest of main's program waits for a later change (Decision 9).
- The other two read-only identities' extra grants (Decision 4), the read-write identities'
  grants, the bucket's legacy reader bindings (main's program already removes them).
- Running it: no workflow calls it; the owner runs it at the cut-over (Migration Plan).

## Decisions

### 1. A command in the repository, run from a shallow clone

`cmd/gcp-bootstrap/main.go` (main's name) is thin; the logic is in `internal/bootstrap`, its
gcloud calls through `internal/run`. In Cloud Shell the operator signs in to GitHub for the
download only (main's `gh auth login … --expiring`), runs `gh repo clone tunnel49/tackler --
--depth 1`, signs out, and runs `go run ./cmd/gcp-bootstrap` in the clone; `go.mod`'s
`toolchain go1.27.5` line makes Go fetch the pinned toolchain, checked against Go's checksum
database (main's `GOTOOLCHAIN=go1.27.5`, now from the repository). **(decided, owner to review)**
Alternative: main's single downloaded file with its own gcloud runner and no internal package;
it duplicates `internal/run` and can't be unit-tested next to the code the way the rest of the
rebuild is.

### 2. Settings (main's)

Environment: `PROJECT` (seed project ID), `ORG` (organization ID), `BILLING` (billing account
ID), required; `REPO` (default `tunnel49/tackler`); `PLAN=1` for the preview. A missing required
setting stops before any call, exit 2, with main's message form: `set first: PROJECT (the seed
project ID), …; docs/bootstrap.md reads them with gcloud`. Location `europe-north1` is a
constant, as on main. Every gcloud call gets the program's own environment plus
`CLOUDSDK_CORE_PROJECT=<PROJECT>` (main's), so the operator's gcloud configuration is untouched.

### 3. Reads first, then changes

The program reads everything before it changes anything, so a failed read changes nothing
(scenario "A failed read stops it before any change"):

1. `gcloud projects describe <PROJECT> --format=value(projectNumber)`: the pool is
   `projects/<number>/locations/global/workloadIdentityPools/github`; the `plan` member is
   `principalSet://iam.googleapis.com/<pool>/attribute.repo_env/<REPO>:plan`.
2. `gcloud kms keyrings list --location=europe-north1 --format=value(name.basename())`: exactly
   one ring (none: "no key ring in <PROJECT> (europe-north1)"; two: "more than one key ring
   found (a, b)", main's wording).
3. `gcloud kms keys list --keyring=<ring> --location=europe-north1 --format=json`: every key
   (its `name` and `labels`); exactly one labelled `tackler-role=state-0-bootstrap`.
4. `gcloud storage buckets list --project=<PROJECT> --filter=labels.tackler-role=state
   --format=value(name)`: exactly one bucket.
5. `get-iam-policy … --format=json` of, in this order: the seed project
   (`gcloud projects`), the organization (`gcloud organizations`), the billing account
   (`gcloud billing accounts`), the ring (`gcloud kms keyrings … --location=`), every key in the
   ring in listed order (`gcloud kms keys … --keyring= --location=`), the bucket (`gcloud
   storage buckets gs://<bucket>`), `gandi-read` and `gandi-write` (`gcloud secrets`), and
   `tackler-bootstrap-ro@<PROJECT>.iam.gserviceaccount.com` (`gcloud iam service-accounts`).

A read that fails stops the run (exit 1, `Stopped: <gcloud's error>` and main's "Fix the cause
and run it again; it picks up from what exists."). "Not found" (gcloud's error names
`NOT_FOUND` or "not found", main's test) is not a failure only for the two secrets, which an
organization bootstrapped but never applied doesn't have: they are skipped. A missing
`tackler-bootstrap-ro` stops the run naming it; the program creates nothing (Decision 9).

### 4. What it manages: two members, exact

The program manages exactly two members: `serviceAccount:tackler-bootstrap-ro@<PROJECT>.iam.gserviceaccount.com`
and the `plan` member of Decision 3. On every policy it reads, the wanted bindings for them are:

| Policy | Member | Role | Condition |
|---|---|---|---|
| `tackler-bootstrap-ro` account | `plan` | `roles/iam.serviceAccountTokenCreator` | |
| the key labelled `tackler-role=state-0-bootstrap` | `-ro` | `roles/cloudkms.cryptoKeyEncrypterDecrypter` | |
| the bucket | `-ro` | `roles/storage.objectViewer` | title `0-bootstrap only`, expression `resource.type == "storage.googleapis.com/Bucket" \|\| resource.name.startsWith("projects/_/buckets/<bucket>/objects/0-bootstrap/")` |

These are, character for character, stage 0's grants for the same pair (5a's
`impersonate["bootstrap-ro"]`, `state["bootstrap-ro"]`, `google_storage_bucket_iam_member.state["bootstrap-ro"]`),
so stage 0 adopts them unchanged later. Every other binding on those policies that names either
member is removed; a binding is identified by role, member and condition (title and expression;
none counts as none), as main's `policy.has`. Bindings of any other member are never touched,
and the program reads no other account's policy, so the `plan` environment's right to act as
`tackler-resman-ro` and `tackler-workloads-ro` is untouched by construction.
**(decided, owner to review)** (a) Sweep, not a named list: everything naming the two members
on those policies goes, so a grant the analysis missed goes too; alternative: main's named
`absent` list of the thirteen roles, two bucket grants and three `plan` grants. (b) The `plan`
environment's extra grants are removed here as well, though point 7 names only the read-only
identity: point 2 says the `plan` environment holds nothing else, stage 0 can't remove them
(additive) and this program is the run allowed to change access outside a stage's state;
alternative: leave them to the owner's list. (c) Only the first stage's read-only identity: the
other two read-only identities' extra grants (first-state and lock grants of `resman-ro` and
`workloads-ro`, `resman-ro`'s `outputs/` read, `resman-ro`'s `roles/browser` and
`roles/iam.securityReviewer` on the `units` folder) stay on the owner's cut-over list;
alternative: sweep all three `-ro` accounts on the bucket and the `units` folder, which would
copy more of stage 0's table into the program and need the `units` folder's ID.

### 5. Changes: one gcloud call per binding

All additions first, then all removals, each in the read order of Decision 3, so access never
falls below the minimal during a run. Each is `gcloud <group> add-iam-policy-binding` or
`remove-iam-policy-binding <id> [location flags] --member=<m> --role=<r>`, plus:
`--condition=title=<title>,expression=<expression>` for a conditional binding (main's form);
`--condition=None` for an unconditional binding on the project, the organization and the bucket
(main's `none`: gcloud asks otherwise once the policy holds a condition); nothing on the other
kinds. A conditional binding whose title or expression holds a comma, which the inline form
can't carry, is passed as `--condition-from-file=<file>` (JSON `{"title","expression"}`) in a
fresh directory under the system's temporary directory, removed afterwards. A change that fails
stops the run (exit 1, `Stopped:` naming the grant and gcloud's error); later changes are not
made. **(decided, owner to review)** Per-binding calls rather than `set-iam-policy` with the
whole edited policy: narrower (no risk of dropping fields of the organization's policy it
doesn't model), gcloud retries on the etag itself, and the calls are what the tests read;
alternative: one `set-iam-policy` per policy with its etag.

### 6. Output and preview (main's)

`PLAN=1` prints `PLAN=1: reading only; nothing will be changed.` first and makes no changing
call. Every change is one line under a heading per object, `== <kind> <id>`, written
`  + <role> on <kind> <id>: <member>` or `  - …`, with ` (<condition title>)` for a conditional
binding; kinds `project`, `organization`, `billing account`, `key ring`, `key`, `bucket`
(`gs://<bucket>`), `secret`, `service account`. A heading is printed only when its object has
a change. The run prints the same lines (as it makes each change). Endings, main's: `No changes:
everything already matches.`; preview `<n> changes to make. Run it again without PLAN=1 to make
them.`; run `<n> changes made.` Exit 0 for all three. Main's printing of repository variables
is not carried over (nothing here finds the folders; Decision 9).

### 7. Test conventions: "an organization set up from main"

Behaviour tests in `tests/behaviour/gcp-bootstrap/` build `./cmd/gcp-bootstrap` and run it with
`clitest.Run` and the fake `gcloud`, settings `PROJECT=t49-seedaa`, `ORG=100000000001`,
`BILLING=AAAAAA-BBBBBB-CCCCCC`, `REPO=example/tackler`, no `GOOGLE_*` or `CLOUDSDK_*` beyond what
the program sets. The fake answers project number `123456789012`, ring `t49-ringaa`, keys
`t49-st0aaa` (`state-0-bootstrap`), `t49-st1aaa`, `t49-st2aaa`, `t49-apprdo` (`app-readonly`),
`t49-apprep`, `t49-applab`, `t49-applan`, bucket `t49-tackler-state-aaaaaa` (5a's test values).

"Set up from main" is a fixture of `get-iam-policy` answers as main's bootstrap program and
stage 0 leave them: `-ro`'s thirteen viewer roles (seed project six, organization six, billing
one); `-rw`'s roles from `stages:`; the admin groups' roles; the ring's `cloudkms.viewer` for
`plan`, approved `apply` and `app-import` and `tacklerImportJobs` for `app-import`; each state
key's `cryptoKeyEncrypterDecrypter` for its stage's two accounts; the read-only App key's
`cloudkms.signer` for `plan` and `apply`, the other App keys' for `apply`, and
`tacklerKeyImporter` for `app-import`; on the bucket, each `-ro`'s prefix read, first-state
(`objectCreator`, title `<stage> first state`) and lock (`objectUser`, title `<stage> lock`)
grants, each `-rw`'s `objectUser`, the `outputs/` grants of `resman-ro` and `workloads-ro`, and
`projectOwner`'s legacy owner role; `gandi-read`'s `secretAccessor` for `plan` and `apply`,
`gandi-write`'s for `apply`; `plan`'s `serviceAccountTokenCreator` on `tackler-bootstrap-ro`.
Changing calls are answered exit 0 by prefix rules, except in preview tests, which script none.

"Afterwards X holds Y" is read by replaying the recorded `add-`/`remove-iam-policy-binding`
calls on the fixture's policies (a helper in the test package); "changes nothing" means no
recorded call contains `add-iam-policy-binding`, `remove-iam-policy-binding`, `set-iam-policy`,
`create` or `delete`. Decisions 3 to 6 are the tests' interface, as 5a's Decision 6 is for stage
0's tests. Every test names its scenario.

### 8. Unit tests next to the code

`internal/bootstrap` gets unit tests (package `bootstrap_test`, exposed API) for the mechanics:
settings, the policy comparison (condition equality, members in shared bindings), the command
forms of Decision 5 including `--condition-from-file`, the not-found test, and the endings.

### 9. Left for later

Main's program also enables the seed project's APIs, creates or undeletes and sets back the
pool and provider, creates the ring, stage 0's state key, the bucket (and its settings,
`outputs/1-resman.json`, removal of the legacy reader bindings), folder `units`, the two
accounts, grants `-rw`'s impersonation and roles, sets two org policies (holding
`orgpolicy.policyAdmin` only for that step) and prints the repository variables. None of it is
needed for point 7, and against the kept organization each is a no-op (00-kept-from-main:
everything exists). **(decided, owner to review)** They come back as a later change ("the
bootstrap program from nothing"), built on this one, with names and key lookups from
`00-kept-from-main.md` and stage 0's inputs. Until then the program stops on an organization
without the kept objects instead of creating them.

## Risks / Trade-offs

- [Running it removes grants main's Plan uses (`-ro` viewer roles, first state, lock; `plan`'s
  ring listing, read-only App signing, `gandi-read`): main's Plan and drift check fail after
  it] → it is a cut-over step, run only once main is the rebuild (docs/bootstrap.md, Migration
  Plan). Main's stage 0, if applied again, would re-add them; at the cut-over its code is gone.
- [The wanted bucket condition is written twice, in stage 0's HCL and in the program] → a unit
  test pins the program's text; both quote 5a's Decision 6. A mismatch would show as a removal
  plus an addition in the preview, which the owner reads before running.
- [gcloud's `--condition` on `kms`, `secrets` and `iam service-accounts` removals, and
  conditional bindings read from a project or organization policy (policy version 3), are
  untested on real gcloud] → the preview shows each line first; a refused call stops the run,
  which can be run again. None of the fixture's bindings on those kinds has a condition.
- [A sweep removes a grant to `-ro` or `plan` that someone added by hand on purpose] → by the
  specs none may exist; the preview lists every removal before a run.
- [Cloud Shell's Go older than 1.21 can't fetch the pinned toolchain] → Cloud Shell's Go is
  newer; docs/bootstrap.md says to check `go version`.

## Migration Plan

Nothing is run by this change; it adds code, tests and docs. At the cut-over the owner runs it
in Cloud Shell, first with `PLAN=1`, reads the removals, then without (docs/bootstrap.md).
Rollback of a run: re-grant by hand from the preview's lines (each names role, object, member
and condition), or run main's program again, which re-adds main's grants.

## Open Questions

- Whether `gcloud billing accounts get-iam-policy` and `gcloud kms keys list --format=json` give
  exactly the field names the program reads; settled by the first preview, which only reads.
