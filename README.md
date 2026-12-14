# tackler (spec-first rebuild)

A rebuild of tackler from OpenSpec specs, with test-driven implementation. `main` keeps the
previous implementation, which still owns the live state until the cut-over.

- Behaviour: `openspec/specs/`. How it fits together: [docs/design.md](docs/design.md).
- Commands so far: `stage plan <stage>` plans one stage against its state only; `stage plan-run`
  plans the stages in order, stops at the first with changes and seals that stage to apply,
  showing its plan ID (the "Setup · Plan" workflow, which when started by hand can also be given
  objects to untaint, sealed with the plan and untainted by Apply); `plan-id check-run` and
  `plan-id open <dir>` check a plan ID for Apply; `require-operator` lets a run go on only for
  an Admin or Maintainer of the repository; `stage apply <stage>` plans the opened stage again
  against the live objects and applies that plan only when it proposes the same changes as the
  approved one (the "Setup · Apply" workflow). It applies every stage; stage 2 gets a
  credential per module (read access for its new plan, write access only for the modules the
  approved plan changes, after the plans agree), which it obtains and revokes itself.
- Tests: `go test ./...` from the repository root (needs `tofu` on PATH); the behaviour tests in
  `tests/behaviour/` call the commands' code in-process with a fake gcloud and tofu and a fake
  GitHub API.
