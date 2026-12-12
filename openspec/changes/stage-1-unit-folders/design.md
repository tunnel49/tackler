# Design

## Context

`stage plan 1-resman` already checks that `outputs/0-bootstrap.json` exists (with
`tackler-resman-ro`) and stops before OpenTofu when it doesn't. Apply plans again as
`tackler-resman-rw`, whose grant today is `roles/storage.objectUser` on all of `outputs/`.

## Decisions

1. **Stage 1's code reads the `units` folder's ID with a bucket-object data source**, as main's
   stage 2 reads `outputs/1-resman.json`. Alternative: `stage plan` and `stage apply` read the
   object's content and pass it to OpenTofu as an input. Rejected: a second way into OpenTofu
   beside the settings table, in two commands, for a value the code can read itself; the
   command's existence check stays the clear stop. Spec `stage-code` allows it ("values an
   earlier stage hands on in the state bucket").
2. **`tackler-resman-rw` keeps a read of `outputs/0-bootstrap.json`.** Narrowing its write to
   `outputs/1-resman.json` would otherwise take away the read Apply's new plan needs. It reads
   that object and its own; it writes only its own.
3. **No `prevent_destroy` exception path.** Removing a unit means a person deletes the folder and
   removes it from stage 1's state by hand; how is for `docs/`, not code.

## Risks / Trade-offs

- [Pre-change organizations] Stage 0 shows a change (resman-rw's grants) first; a Plan run
  stops there and stage 1 is planned after its Apply.
- [Owner to review, A7] Failing the plan on a removed unit is new compared with main.
