# Design

## Context

`stage plan <stage>` (`internal/stage/stage.go`, `planStage`) runs, for one stage: `gcloud auth
print-access-token --impersonate-service-account=<-ro account>`, `gcloud storage objects describe`
of the state object, then in `tofu/<stage>/` `tofu init -lock=false`, `tofu plan -refresh=false
-lock=false -detailed-exitcode -out=plan.tfplan`, and `tofu show -json plan.tfplan` when there are
changes. `stage plan-run` calls the same `planStage` for each stage it reaches and seals the first
stage with changes. After change 5a the `-ro` identities can read their own state and use their
own key, and nothing else.

What OpenTofu 1.13.11 does with adoption, checked with `/home/user/bin/tofu` against the
`hashicorp/google` 8.12.0 provider from the local mirror, with the network closed, and in the
OpenTofu source and docs (tag `v1.13.11`):

- An `import` block for an address **not in the state** makes `tofu plan` import and read the
  live object even with `-refresh=false` ("Preparing import…", "Refreshing state…", then a
  provider call to `iam.googleapis.com`). With the `-ro` identity that is either a read of a live
  object (if a grant ever allowed it) or a provider permission error that says nothing about
  adoption.
- An `import` block for an address **already in the state** is inert ("An `import` block is
  active only if OpenTofu is not already tracking an object with the address given in `to`",
  `website/docs/language/import/index.mdx`); the plan made no provider call.
- `import` blocks are allowed **only in the root module** ("Import blocks are only allowed in the
  root module", an error at validation).
- `tofu show -json -config` does **not** list `import` blocks, so OpenTofu offers no way to list
  them without planning.
- A saved plan's JSON marks an adoption with `resource_changes[].change.importing` (non-null;
  `id`, or `identity` in 1.13) (`internal/command/jsonplan/plan.go`).
- `tofu show -json` with no plan file shows the state (`values.root_module.resources[].address`
  and `child_modules`), reading only the state through the backend.

Stage 0's code has no `import` blocks (5a), so nothing on spec-first is refused today.

## Goals / Non-Goals

**Goals:**

- Plan stops before `tofu plan` whenever the code would adopt an object not yet in the state,
  with a message that names the stage, the objects and what is needed, decided from the code and
  the state only.
- No plan that imports anything is ever kept, sealed or applied.

**Non-Goals:**

- The approved run that adopts (request 6): only pointed to, as "(not built yet)", like the
  existing no-state stop.
- Any rule on how stage code writes `import` blocks beyond what Plan refuses; no stage code,
  config, workflow or grant changes; the bootstrap program (5c).
- Evaluating OpenTofu expressions (`for_each`, locals, variables) outside OpenTofu.

## Decisions

### 1. Find `import` blocks in the code before planning, check them against the state (decided, owner to review)

`planStage` reads the stage's own code files before any external call for the stage; when there
are `import` blocks with literal addresses, it lists the state's addresses with `tofu show -json`
after `tofu init`, and stops before `tofu plan` when any target is missing from the state.

Order, per stage: (1) find the `import` blocks (Decision 2); a block Plan can't check (Decision
3) or a code file it can't read stops here, before any `gcloud` call; (2) access token, state
generation, `tofu init`, as today; (3) only when step 1 found blocks: `tofu show -json` (no other
argument, same environment as the other `tofu` calls) and the set of managed resource addresses
in it (Decision 4); a failure or non-JSON stops with `can't read the state of stage <stage>`;
(4) targets not in that set, sorted and de-duplicated, stop with the adoption message (Decision
6); (5) `tofu plan` as today.

A stage without `import` blocks makes exactly the calls it makes today, so the existing exact-call
tests and specs ("no `tofu` call other than `init`, `plan` and `show`") hold unchanged; `show`
of the state reads nothing live and takes no lock.

Alternatives considered:

- *Let `tofu plan` run and recognise its failure.* Rejected: it reads (or tries to read) the live
  object, which point 5 forbids, and the error is the provider's, not ours.
- *Ask OpenTofu for the configuration* (`tofu show -json -config`). Rejected: 1.13.11 leaves
  `import` blocks out.
- *Close the network to the provider during `tofu plan`.* Rejected: the `gcs` backend needs the
  same endpoints' network, and it still ends in a confusing error.
- *Refuse every `import` block, in the state or not.* Simpler (no state listing), but then code
  that keeps its `import` blocks after adoption, as OpenTofu intends, could never be planned
  again; the request says only objects not yet in the state stop Plan. Kept as the fallback if
  the scanner proves fragile.

### 2. The block finder (decided, owner to review)

Standard library only, in `internal/stage` (a small file of its own), unit-tested next to it.

- **Files:** the regular files directly in `tofu/<stage>/` (not subdirectories: `import` is
  root-module only, and `tests/` holds `.tftest.hcl`) named `*.tf`, `*.tf.json`, `*.tofu`,
  `*.tofu.json`, skipping what OpenTofu skips (names starting with `.`, ending in `~`, or `#…#`)
  and skipping `X.tf` when `X.tofu` exists and `X.tf.json` when `X.tofu.json` exists (OpenTofu's
  `.tofu` precedence). Override files are scanned like the others.
- **Native syntax** (`.tf`, `.tofu`): a tokenizer that skips `#` and `//` line comments, `/* */`
  comments, quoted strings (with escapes and nested `${ … }`/`%{ … }` templates) and heredocs
  (`<<EOF`, `<<-EOF`, ended by a line holding only the marker), and tracks the nesting of `{}`,
  `[]` and `()`. A top-level identifier `import` followed by `{` opens an import block; in its
  body at depth one, the attribute `to` (its expression up to the end of the line at that depth)
  and whether there is a `for_each` attribute are recorded. An unterminated comment, string or
  heredoc or unbalanced brackets stop Plan with `can't read the code of stage <stage>: <file>`
  (OpenTofu would reject such a file anyway; spec scenario "A code file Plan can't read").
- **JSON syntax** (`.tf.json`, `.tofu.json`): `encoding/json`; the top-level `import` property
  is an object or an array of objects; `to` must be a JSON string, and a `for_each` property is
  recorded. A file that is not JSON stops Plan as above.
- **Literal address:** `to` with whitespace outside strings removed must match
  `(module.N(\[K\])?\.)*T.N(\[K\])?`, with `N`/`T` OpenTofu identifiers and `K` a decimal integer
  or a double-quoted string without `\`, `${` or `%{`. That form is what `tofu show -json` prints
  as an address, so the two compare as strings.

### 3. An `import` block Plan can't check is refused (decided, owner to review)

A block with `for_each`, or whose `to` is not a literal address (Decision 2), needs OpenTofu's
evaluation, and evaluating it means planning, which would already read the live object. So Plan
stops with `stage <stage> has an import block Plan can't check (<file> line <n>); write each
object to adopt in its own import block, with to set to one literal address`. Consequence for
request 6: adoption code that is to stay in a stage after adoption uses one literal block per
object (stage 0's kept objects are a fixed, small set, so this is affordable). Alternative:
evaluate `for_each` with `tofu console` against the state; rejected as fragile and still close to
planning.

### 4. The state's addresses

From `tofu show -json` of the state: `values.root_module.resources[]` and, recursively,
`child_modules[].resources[]`, `mode == "managed"`, their `address`. No `values` (an empty
state) is an empty set. Only managed resources can be adopted, so data sources are left out.

### 5. Backstop: a saved plan that imports is discarded

After `tofu plan` exits 2, the existing `tofu show -json plan.tfplan` is also checked for any
`resource_changes[]` with a non-null `change.importing`. If any, the plan stops with the adoption
message naming those addresses and removes `plan.tfplan`; in the Plan run this happens before
sealing, so nothing is sealed. This only fires if the finder missed a block (and the live read
then succeeded); it keeps the rule "nothing that adopts is ever sealed" independent of the
finder. A plan that exits 0 keeps no saved plan anyway.

### 6. Messages

- Plan: `stage <stage> would adopt <addr>[, <addr>…] (not in its state yet); Plan does not adopt
  objects: the stage needs an approved run that reads the live objects (not built yet)`.
- Apply (Decision 7): `nothing was applied to stage <stage>: the plan would adopt <addr>[, …];
  Apply does not adopt objects: adopting needs an approved run that reads the live objects (not
  built yet)`.
- Addresses are printed as written in the code or the plan; they hold no values. No message
  contains the word "root" (spec "People read 'stage'").

### 7. Apply refuses a plan that imports (decided, owner to review)

`stage apply` stops when the approved plan or the new plan has any `change.importing`, after
both plans are shown as JSON and before `ComparePlans`, so before any write credential is
obtained (stage 2) and before `tofu apply`. Addresses are the union from both plans, sorted. The
read tokens stage 2 made for the new plan are revoked as on every other stop (the existing
revocation on exit). Nothing is written to the run page (it is a stop, not a refusal for a
difference).

Why: Plan never seals a plan that imports (Decisions 1 and 5), and Apply checks the state
generation, so in normal use neither plan imports; but if one does (a plan sealed before this
change, or an `import` block the new plan resolves differently), the comparison would either
apply the adoption (when both plans import the same) or call it a difference and advise setting
the live objects back, which is the wrong advice. Adoption belongs to the approved run of request
6, which can show the approver what is adopted. Alternative: leave Apply to the comparison;
rejected for the reasons above. The requirement "Plans that propose the same changes agree" no
longer lists import; the comparison code's handling of `importing` stays (it is unreachable,
harmless and still unit-tested), to keep this change small.

### 8. No stage-code rule (decided, owner to review)

Whether stage code may hold `import` blocks, and of which form, is left to request 6; Plan's
refusals (Decisions 1 and 3) are the enforcement. A `stage-code` text check ("no `import` block
with `for_each`") was considered, but stage 0 has no `import` blocks, so it could not start as a
failing test, and request 6 may adopt without blocks at all.

## Risks / Trade-offs

- [The finder reads HCL differently from OpenTofu] → It is conservative in what it can't read
  (stops); a missed block is caught by the read-only identity's lack of grants (Plan fails) and by
  the backstop (Decision 5). Unit tests cover comments, strings, heredocs, nested blocks named
  `import` inside other blocks, `.tofu` precedence and JSON forms.
- [A `tofu` upgrade changes `importing` or import semantics] → The toolchain is pinned; the
  behaviour tests use the documented JSON shape; the facts above name the version checked.
- [Import-only plans and the exit code] → An import is a change in OpenTofu's plan, so
  `-detailed-exitcode` gives 2 and the backstop sees it; if it ever gave 0, no plan is kept or
  sealed, so nothing adopts either way.
- [Listing the state is one more read of it] → Only for stages with `import` blocks, through the
  same backend and access as `tofu plan`; no lock.

## Open Questions

- Whether request 6's adopting run will use `import` blocks at all (it may use `tofu import` in
  the approved run). Either way this change's behaviour holds.
