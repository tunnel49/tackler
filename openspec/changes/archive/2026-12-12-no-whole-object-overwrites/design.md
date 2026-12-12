# Design

## Context

See proposal.md, Why. Today:

- `tofu/0-bootstrap/` grants only with `google_*_iam_member` resources (organization, folder,
  billing account, project, service account, key ring, key, bucket, secret); its custom roles
  (`google_project_iam_custom_role`) and identity pool are not grants.
- `internal/bootstrap` changes access only with `gcloud … add-iam-policy-binding` and
  `remove-iam-policy-binding`, one member, one role, at most one condition per call
  (`bootstrap-program`, "changes one grant at a time"; unit test `internal/bootstrap/table_test.go`
  and behaviour test "A run adds and removes single grants only").
- `internal/apptoken` sends only `POST` (installation token) and `DELETE` (revocation) to
  GitHub. No workflow or action under `.github/` calls `gh api` with `PUT` or `set-iam-policy`.
- `internal/testsupport/fakecli` fails a call that matches no scripted rule with exit 99, but a
  test that scripts a broad prefix (`gcloud projects`) would answer a `set-iam-policy` too.

So nothing breaks the rule; this change makes it a tested rule.

## Goals / Non-Goals

**Goals:**
- A failing test the moment any code Tackler runs uses a whole-policy call or an authoritative
  IAM resource, whoever writes it.
- Checks that are cheap (text, no network, no build of stages beyond what the suites already do)
  and can't pass by reading nothing.

**Non-Goals:**
- Proving per-item behaviour of the provider or of `gcloud` itself:
  `gcloud storage buckets add-iam-policy-binding` reads the bucket's policy and writes it back
  with its etag; it changes one binding and fails on a concurrent change, which is what the rule
  asks for (Risks).
- Organization policies (`google_org_policy_policy`): one constraint is one item; not covered.
- Tackler's own GitHub provider: when it is added under `cmd/`/`internal/`, the GitHub check
  covers it (Decision 3); its resources' design is its own change.

## Decisions

### 1. Where the rule lives: a new capability plus a stage-code requirement

The rule applies to everything Tackler runs, so its general form is a new capability,
`object-writes`, rather than a line in each command's spec. Stage code gets its own concrete
requirement in `stage-code`, which already holds the rules every stage's code follows, because
"authoritative resource" means something only for stage code. `bootstrap-program`'s requirement
"changes one grant at a time" stays: it is the same rule for that program, with a behaviour
scenario over a real run. Alternatives: only `stage-code` plus `bootstrap-program` (leaves
workflows, `internal/stage`, `internal/apptoken` and future commands uncovered); a requirement
in every command spec (repeated, and easy to forget in the next spec).

### 2. Stage code: a text check over every stage, by resource type

`tests/behaviour/stages/code_test.go` gets scenario "No stage uses an authoritative IAM or ACL
resource", using the block reader the other text checks use (`blocks(readStage(...))`), over
every `tofu/<n>-<name>/` directory found (not a fixed list), modules included (`modules/**`).
Refused block types (`resource` unless noted):

| Pattern | Why |
|---|---|
| `^google(-beta)?_.+_iam_policy$` | sets the object's whole policy |
| `^google(-beta)?_.+_iam_binding$` | sets every member of one role |
| `^google(-beta)?_.+_iam_audit_config$` | sets a service's whole audit-log config; no per-item form exists, so a need for it is its own change |
| data `google_iam_policy` | only used to feed `_iam_policy` |
| `google_storage_bucket_acl`, `google_storage_object_acl`, `google_storage_default_object_acl` | set a whole ACL (`*_access_control` is the per-entity form) |

Not to pass by reading nothing, the test also requires that it found at least one block whose
type ends in `_iam_member` in `0-bootstrap`. A plan-time check (`tofu test`) was considered: it
needs a run per stage and sees only what the test inputs plan, while the text check sees every
block, including ones a `count = 0` hides.

### 3. Programs: one text check over the code Tackler runs

A new `tests/behaviour/object-writes/` package reads, as text:

- Go: every `.go` file under `cmd/` and `internal/`, except `_test.go` files and
  `internal/testsupport/` (test code and fakes name the refused calls on purpose).
- `.github/workflows/*.yaml` and `.github/actions/**`.
- `tofu/**/*.tf` (a `local-exec` could call `gcloud`).

Scenario "No program holds a whole-policy call": no file holds `set-iam-policy` or
`setIamPolicy`. Scenario "No program replaces a whole object over the GitHub API": no Go file
holds `http.MethodPut` or the string literal `"PUT"`, and no workflow or action holds
`-X PUT`, `--method PUT`, `--method=PUT` or `--request PUT` (any case). A blanket `PUT` ban is
stricter than "whole object": GitHub also uses `PUT` for some per-item calls (add a
collaborator, set a secret). Today no command sends any `PUT`, so the ban costs nothing; the
first change that needs a per-item `PUT` narrows this check to a list of allowed paths, in its
own design. An endpoint list of whole-object `PUT`s (topics, issue labels, branch protection, …)
was the alternative: it silently misses any endpoint not on the list.

Like Decision 2, each check fails if it read no file of a kind it expects (no `.go` file, no
workflow).

These checks live under `tests/behaviour/` with the other text checks (workflows, stage code),
so `go test ./tests/...` runs them; they need no binary and no `tofu`.

### 4. The stand-in `gcloud` refuses whole-policy calls

`fakecli`'s program checks, before any scripted rule, whether it is `gcloud` and an argument is
`set-iam-policy`. If so it records the call with `Refused: true` (new field on `Call`), writes
`fakecli: set-iam-policy replaces a whole access policy (spec object-writes)` to stderr and
exits with a new code `RefusedExit = 98`. A test cannot script it away. This catches a verb built
at run time, which the text check of Decision 3 can't see, in every suite that uses the fakes,
at the cost of one comparison. Unit test in `internal/testsupport/fakecli/fakecli_test.go`
(scenario "A whole-policy call fails under test"). The fake GitHub API needs no counterpart: it
serves no `PUT` route, so such a request already fails.

### 5. Red for checks that today's code already passes

The code already complies, so the behaviour tests can't be seen failing on it. Red is shown, as
the test list's first case, by pointing each check at a temporary copy with one planted
violation (a `google_project_iam_binding` block in a copied stage; a `set-iam-policy` string and
an `http.MethodPut` in a copied `internal/` file; `gh api -X PUT` in a copied workflow): the
check functions take a root directory, the scenario tests pass the repository root. The
planted-violation cases stay as tests, so the checks can't rot into reading nothing.

## Risks / Trade-offs

- [The text check matches a comment or a log line that mentions `set-iam-policy`] → Accepted:
  rewording the comment is cheaper than parsing Go; the failure names the file and line.
- [A per-item gcloud command still writes the whole policy under the hood (read, modify, write
  with etag)] → It changes one binding and fails on a concurrent change rather than dropping
  it; that is the per-item call the rule asks for.
- [The blanket `PUT` ban blocks a legitimate per-item call later] → That change narrows the
  check (Decision 3), as the spec's Purpose allows.
- [A Google resource added under a new provider name, such as `google-beta`] → The patterns
  take both prefixes.
