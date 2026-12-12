# Design

## Context

Stage 1's code doesn't exist yet (the rest of request 7), yet "if stage 0 has handed nothing on
yet, the plan stops and says so" belongs to this change. Stage 0 already grants
`tackler-resman-rw` `roles/storage.objectUser` on all of `outputs/` and the stage 2 identities
read all of `outputs/` (spec `stage-access`, kept from main).

## Goals / Non-Goals

**Goals:** stage 0 hands the `units` folder's ID on; the two narrow grants; Plan of stage 1
stops clearly when nothing was handed on.

**Non-Goals:** stage 1's code; narrowing `resman-rw`'s or stage 2's existing `outputs/` access.

## Decisions

1. **The "nothing handed on" stop lives in `stage plan`, before OpenTofu.** Alternative: stage
   1's code reads the object and fails. Rejected for now: that code doesn't exist, and a missing
   object would surface as a provider error rather than a message naming the cause. Stage 1's
   change may add a read in its own code; the command's check stays the clear stop.
2. **Not in `bootstrap.targets`.** The bootstrap set holds only what Plan and Apply of stage 0
   need; the `units` folder isn't in it, so the object it hands on can't be either. The first
   Plan and Apply after the bootstrap create both. Not a choice in practice; recorded so nobody
   adds it.

## Risks / Trade-offs

- `tackler-resman-rw` can still overwrite `outputs/0-bootstrap.json` (its grant covers all of
  `outputs/`), and the stage 2 identities can read it (harmless: not secret). Narrowing
  `resman-rw` to its own object belongs with stage 1's hand-on, when that object is named;
  owner to review.
- An organization where stage 0 was applied before this change: a Plan run stops at stage 0
  (one object, two grants) and stage 1 is reached the run after.
