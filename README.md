# tackler (spec-first rebuild)

A rebuild of tackler from OpenSpec specs, with test-driven implementation. `main` keeps the
previous implementation, which still owns the live state until the cut-over.

- Behaviour: `openspec/specs/`. How it fits together: [docs/design.md](docs/design.md).
- Commands so far: `stage plan <stage>` plans one stage against its state only; `stage plan-run`
  plans the stages in order and stops at the first with changes (the "Setup · Plan" workflow).
- Tests: `go test ./...` from the repository root; add `-count=1` for the behaviour tests in
  `tests/behaviour/`, which run the built commands with a fake gcloud and tofu.
