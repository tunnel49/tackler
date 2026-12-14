## Context

The held branch `untaint-workflow` built a separate Setup · Untaint workflow. The owner chose
instead to carry every maintenance operation through the existing Plan → Apply flow (tackler#132,
folding in tackler#48): Plan shows and seals, Apply's approver runs it. Stage 0 (the Workload
Identity mapping) stays as it is: no new workflow needs the read-write identity.

## Decision 1: Two inputs, one operation per line or per `;`

Setup · Plan gets two optional `workflow_dispatch` inputs, `stage` and `operations`, passed to
`stage plan-run` as `OPERATIONS_STAGE` and `OPERATIONS` through `env:` only. GitHub's dispatch
form has one-line text boxes, so `;` separates operations as well as line ends (`gh workflow run
-f operations=…` can send lines). A first line `stage <name>` was the alternative; a separate
input is plainer and the command checks it the same way.

Syntax: `untaint <address>`, `import <address> <id>`, `forget <address>`, `move <from> <to>`,
words separated by spaces or tabs. An address is one literal resource address, as an `import`
block's `to` must be for Plan's existing check (`LiteralAddress`); `;` inside a quoted index key
does not split. An id is one word that doesn't start with `-` and holds no `"`, `\`, `${` or
`%{`, so it goes into the generated block as a plain string. Each operation is kept in a
canonical form (one space between words).

`forget` takes no instance key: OpenTofu refuses one in a `removed` block's `from`
("Resource instance address with keys is not allowed", checked with OpenTofu 1.13).

An address appears in one operation at most. OpenTofu refuses `removed` and `import` (or `moved`)
on one address in one plan, and untainting an object that another operation moves or forgets
says nothing useful. Refusing any repeat is the simplest rule that covers them.

The parser lives in its own package, used by `stage` (Plan and Apply) and `plan-id` (the
record), which can't import `stage`. `LiteralAddress` moves there; `stage` keeps its name.

## Decision 2: Checks come from the stage's own plan without the operations

Whether an address is "in the code" includes module calls, `count` and `for_each`, which a static
reading of the code can't tell reliably. The run already plans the stage without operations
(that plan keeps every existing check: committed `import` blocks and an importing plan are still
refused). With operations it reads that plan's JSON: `prior_state` says what is in the state and
tainted (it is the state, as the plan is made with `-refresh=false`), `resource_changes` says
what the code would create (`create`: in the code, not in the state) or destroy (`delete`: in the
state, no longer in the code). No extra plan (only a `tofu show -json` of it, also when it has no changes), and OpenTofu's
own reading of the code decides.
That plan is discarded.

Apply checks again from `tofu show -json` of the live state (`StateObjects`, from the untaint
branch): the code is the same (plan-id open refuses another commit), only the state can have
moved, and the state generation check already stops most of that.

## Decision 3: Plan works on a copy of the stage, never the bucket's state

The read-only identity can read but not write the state, and Plan must not change it. With
operations, the run copies the stage directory (code, `.terraform`, lock) to
`tofu/.operations-<stage>/` (the same depth, so `../../config` still resolves), adds a
`_override.tf` that sets a `local` backend, and runs `tofu init -migrate-state -force-copy
-lock=false` there: OpenTofu copies the state from the bucket into a local file, encrypted with
the stage's key as every state is. In that copy it runs `tofu untaint -lock=false` for each
untaint, writes the run-only `import`/`removed`/`moved` blocks, and plans with the usual flags.
The saved plan is copied into `tofu/<stage>/` and sealed with the stage's own `.terraform`
(whose backend is still the bucket, which Apply uses). The copy is removed at the end.

Checked by hand with OpenTofu 1.13 and a local key provider: the migration copies an encrypted
state, untaint changes only the copy, and `tofu show -json` of the copy's plan in the stage
directory works. Alternatives: editing the state JSON ourselves (writes a decrypted state to
disk, and depends on the state format); `-state=` (only for the local backend).

An import reads the named object: that is how OpenTofu imports, and it is what the approver
needs to see. It is the one live read Plan makes (stage-plan's requirement says so). If the
read-only identity can't read that object, OpenTofu's message is shown.

## Decision 4: The record holds the operations; open reports them

`plan-meta.json` gets `operations`, the canonical lines in order, written only when there are
any: a run without operations seals exactly what it sealed before, so its plan ID is unchanged.
The plan ID hashes the record, so Apply can't be given other operations. `plan-id open` checks
each line with the same parser (and the one-address rule) and writes `operations=` with the lines
joined by `; `, which the parser reads back; Apply's workflow passes that output to
`stage apply` as `OPERATIONS`.

## Decision 5: With operations, a stage is always sealed

An untaint alone may leave a plan with no changes, but it still changes the state, so the
operations' stage is reported and sealed whatever `tofu plan` exits with. An earlier stage with
changes stops the run without sealing anything: sealing that stage instead would show the
approver a plan ID that does not hold the operations they asked for.

## Decision 6: Apply untaints last before planning

Apply's order: settings and operations parsed; key, read-write access, state generation; live
state shown and each operation checked; stage 2's read credentials; then `tofu untaint` (with
the lock) for each untaint; run-only blocks written into `tofu/<stage>/sealed-operations.tf` (the
name Plan's copy uses too; removed when Apply ends); new plan; comparison. The untaint is the one write before the comparison: everything that
can fail before it has been checked. If the plans then differ, the untaint stays (the approver
asked for it, and undoing it would be a second unapproved write); the message says so and the
next Plan shows the stage as it is.

Imports are allowed in either plan exactly for the addresses of import operations; any other
import still stops Apply as before.

## Risks

- The mechanics of Decision 3 are proved against OpenTofu by hand, not in CI: the behaviour tests
  use the fake `tofu`. A wrong flag would fail the first real Plan with OpenTofu's message, before
  anything is sealed.
- An import operation in Plan needs the read-only identity to read that object.
