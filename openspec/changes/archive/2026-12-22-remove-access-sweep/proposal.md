## Why

`gcp-bootstrap access`, the cut-over's access sweep, sets the grants of three `tackler-*-ro`
accounts, two of which stage 0 is about to remove (tackler#176). It can't run on the live
organization any more either: it finds stage 0's key by the label `tackler-role=state-0-bootstrap`,
which that key no longer has. Issue: tackler#277.

## What Changes

- `gcp-bootstrap` has one job, setting up a new organization, and takes no argument. Any
  argument, `access` included, prints the usage and stops before any call.
- The sweep's code, tests and docs go.

## Capabilities

### New Capabilities

### Modified Capabilities
- `bootstrap-program`: the sweep's requirements go; the program's argument and the credential-free
  tests are stated for the one job left.

## Impact

`internal/bootstrap`, `cmd/gcp-bootstrap`, `tests/behaviour/gcp-bootstrap/`, `docs/bootstrap.md`,
`docs/design.md`, `CLAUDE.md`. No stage, workflow, Plan or Apply change. The sweep was never run,
so grants main gave the `plan` environment beyond stage 0's may still be live: tackler#94 stays
open for them.
