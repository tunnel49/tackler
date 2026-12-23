# Tackler

tunnel49's setup as code: the Google Cloud organization and GitHub, managed with OpenTofu.

- What it does: `openspec/specs/`. How it fits together: [docs/design.md](docs/design.md). Where it
  differs from Google's Fabric FAST: [docs/fast.md](docs/fast.md).
- A push starts "Setup · Plan", which plans the stages in order, stops at the first with changes and
  shows its plan ID. "Setup · Apply" applies the plan with that ID, once it is on `main`.
- Setting up a new organization: [docs/bootstrap.md](docs/bootstrap.md).
- Tests: `go test ./...` (needs `tofu` on PATH). They use fakes and never call Google Cloud or GitHub.
