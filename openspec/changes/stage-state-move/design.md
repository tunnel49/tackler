## Context

A stage's state is `gs://<STATE_BUCKET>/<stage>/default.tfstate`, encrypted client-side with the
stage's state key (`TF_ENCRYPTION`). FAST's buckets have random names (`t49-` and six), labelled
`tackler-role=<FAST name>`; the `iac-*` accounts already hold the state key of the stage they
stand for, and object roles on their place only.

## Decisions

### Decision 1: The place is a committed file, read as text before any call

`tofu/<stage>/state-place.json`:

```json
{"bucket": "iac-stage-state", "prefix": "2-project-factory", "accounts": "iac-pf",
 "from": {"bucket": "state", "prefix": "2-project-factory", "accounts": "tackler-project-factory"}}
```

`bucket` is a `tackler-role` label (`state` is `STATE_BUCKET`, the old bucket, which has no such
label), `accounts` the stem of `<stem>-ro`/`-rw@<seed>.iam.gserviceaccount.com`. Exactly these
fields; `from` optional. No file: `state`, the stage's name, `tackler-<name>`. The seal covers the
file like the rest of the stage directory. Picked over a table in Go so a move is code a pull
request shows, and so behaviour tests can declare one. FAST hands each stage its backend in a
providers file in `iac-outputs`; Tackler's file is the committed counterpart (docs/fast.md).

### Decision 2: Buckets are found by label with the job's own sign-in

As the keys are found on the ring: one listing of the seed project's buckets, only when a stage
names a labelled bucket. Exactly one bucket per label, or Plan/Apply stops. The plan and apply
environments need a grant to list buckets (names and labels, no objects): a separate stage 0
change, applied before the first move.

### Decision 3: A byte-for-byte copy, through the job, never overwriting

The state stays encrypted with the same key, so the move is an object copy, not a `tofu state`
operation. No account can both read the old place and write the new one, so Apply reads the
object as the old `-rw` into a temporary file (never shown, removed at the end) and writes it as
the new `-rw` only if no object exists there (generation precondition 0), and only if the old
object's generation is still the sealed one (read with that precondition). The new plan, as the
new `-ro`, reads the copy back with the new identity and the key.

### Decision 4: A done move is recognised by the new place's state

Plan checks the new place first: a state there is used and `from` ignored. So a copy that
succeeded before a later failure is not repeated, and the next Plan plans from the new place.
Nothing deletes or changes the old state; the contract step (tackler#176) does.
