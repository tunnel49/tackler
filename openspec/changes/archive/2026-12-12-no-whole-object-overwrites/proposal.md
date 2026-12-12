# Proposal

## Why

Reviewing changes 2 to 5c, the owner made a rule of what the bootstrap program already does
(change 5c, Decision 5): Tackler never replaces a whole access policy or a whole object's
settings at once, anywhere, only single grants and single items
(`docs/owner-review.md`, "Replaced", "No whole-object overwrites"). A whole-object write drops
whatever someone or something else added since it was read, so one wrong or stale input can
take away access Tackler doesn't manage. Today the code follows the rule by accident; nothing
stops the next change from breaking it.

## What Changes

- New rule for everything Tackler runs (Go commands and their logic, workflows and actions,
  stage code): no call that sets a whole access policy (`gcloud … set-iam-policy`, the REST
  `setIamPolicy` method) and no request that replaces a whole object over the GitHub API where
  a per-item request exists. Checked by tests that read the code, and by the stand-in `gcloud`
  refusing such a call in every test, whatever the test scripted.
- New rule for stage code: access is granted one member at a time; no stage uses an
  authoritative IAM resource (`google_*_iam_policy`, `google_*_iam_binding`,
  `google_*_iam_audit_config`, the `google_iam_policy` data source) or a whole-ACL resource.
  Checked by a text check over every `tofu/<n>-<name>/`, modules included.
- Either rule can change later, by a change of its own that names the real need.
- Docs: a `CLAUDE.md` Rules line, a `docs/design.md` section, and the entry leaves
  `docs/owner-review.md`'s "Replaced" list.
- Nothing in today's code breaks the rules: no behaviour of a command or stage changes.

## Capabilities

### New Capabilities

- `object-writes`: how Tackler's programs change live objects: one item at a time, never by
  replacing a whole policy or object. Requirement "Tackler never replaces a whole policy or
  object" (scenarios "No program holds a whole-policy call", "No program replaces a whole
  object over the GitHub API", "A whole-policy call fails under test").

### Modified Capabilities

- `stage-code`: added requirement "Stage code grants access one member at a time" (scenario
  "No stage uses an authoritative IAM or ACL resource"). `bootstrap-program`'s "The bootstrap
  program changes one grant at a time" stays as it is: it is the same rule, made concrete for
  that program, and its scenario keeps checking it.

## Impact

- Tests: a new `tests/behaviour/object-writes/` (text checks over `cmd/`, `internal/`,
  `.github/`, `tofu/`); a new scenario in `tests/behaviour/stages/code_test.go`;
  `internal/testsupport/fakecli` refuses `set-iam-policy` before its scripted rules (unit test
  next to it).
- Code: none outside test support; `tofu/0-bootstrap/` already uses only `_iam_member`
  resources and `internal/bootstrap` only `add-`/`remove-iam-policy-binding`.
- Docs: `CLAUDE.md`, `docs/design.md`, `docs/owner-review.md`.
- Nothing is planned or applied; no call to Google Cloud, GitHub or Gandi.
