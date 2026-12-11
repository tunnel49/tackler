# tackler (spec-first rebuild)

A rebuild of tackler from OpenSpec specs, with test-driven implementation. `main` keeps the
previous implementation, which still owns the live state until the cut-over.

- Behaviour: `openspec/specs/`. How it fits together: [docs/design.md](docs/design.md).
- Commands so far: `stage plan <stage>` plans one stage against its state only (below).
- Tests: `go test -count=1 ./...` from the repository root (unit tests next to the code,
  behaviour tests in `tests/behaviour/` that run the built commands with a fake gcloud and tofu).

## Plan one stage

```
STATE_BUCKET=<bucket> SEED_PROJECT=<seed> \
  STATE_KEY=projects/<p>/locations/<l>/keyRings/<r>/cryptoKeys/<stage key> \
  go run ./cmd/stage plan 2-workloads
```

It needs gcloud signed in as an identity that may act as `tackler-workloads-ro`, and a stage that
already has a state. Agents never run it against the real organization.
