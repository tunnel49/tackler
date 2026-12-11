# tackler (spec-first rebuild)

A rebuild of tackler from OpenSpec specs, with test-driven implementation. `main` keeps the
previous implementation, which still owns the live state until the cut-over.

- Behaviour: `openspec/specs/`. How it fits together: [docs/design.md](docs/design.md).
- Commands so far: `stage plan <stage>` plans one stage against its state only (below).
- Tests: `go test -count=1 ./...` from the repository root (unit tests next to the code,
  behaviour tests in `tests/behaviour/` that run the built commands with a fake gcloud and tofu).

## Plan one stage

```
STATE_BUCKET=<bucket> KEYRING=projects/<p>/locations/<l>/keyRings/<r> SEED_PROJECT=<seed> \
  go run ./cmd/stage plan 2-workloads
```

It needs gcloud signed in as an identity that may list the ring's keys and act as
`tackler-workloads-ro`. Agents never run it against the real organization.
