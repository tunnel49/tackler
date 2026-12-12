## Why

Stage 2 is meant to manage GitHub issue labels (change request 9), and main says Tackler's own
provider is the only thing that ever talks to GitHub for it: providers run with wide access, so
GitHub objects are only managed by code Tackler owns. The rebuild has no provider yet. This
change brings the provider with its one finished resource, the issue label, as main has it;
the stage 2 labels module, the configuration, the App and stage 2's code follow in a second
change (9b).

## What Changes

- New: Tackler's own OpenTofu provider for GitHub, installed as `tunnel49.local/tackler/github`
  from a local directory (never from a registry), with one resource, `github_label` (main's
  name), and no data source.
- A label is read before it is written; only what differs is written, one label per request.
  Updates use `PATCH`; the provider never sends `PUT` (spec `object-writes`).
- A planned label that is missing is created; a label recoloured or deleted outside Tackler is
  set back by the next plan that reads it (request point 4).
- A new name renames the label in place, so issues keep it; only a move to another repository
  replaces it (request point 3, as main does).
- Labels the configuration does not hold are never read, changed or deleted; only a label in
  the state that left the configuration is deleted (request point 2).
- A label is created with exactly the name, colour and description it is given: no mark of
  Tackler (request point 8).
- A plan made from the state alone sends no request, so stage 2 can be planned with the
  placeholder token `none` (spec `stage-plan`); the token is given anew at apply and is never
  kept in the saved plan or the state, so Apply can write with another credential than Plan.
- A repository the token can't see stops the read and keeps the label in the state, instead of
  taking it as deleted; GitHub's refusals are explained.
- **Departure from main**: the provider adopts nothing; an `import` of a label fails. Main's
  label resource could be imported; adopting what exists waits for the adopt mode (tackler
  issue 48).

Not in this change: the labels module and `config/github/labels.yaml` (with main's
`tackler:smoke`), the labels App, building the provider for Plan and Apply, stage 2's code and
its check that every GitHub resource names a module's provider configuration (request points 1,
5, 6 and 7), and a rename by a configuration key change with main's `moved` note: all 9b.

Owner-review option (A9, not built): a plan that would delete a label could fail unless the
configuration change says the deletion is meant. Without it, a rename without its `moved` note
would delete the label from every issue, and the only protection is a comment in a file.

Noted for 9b: spec `stage-apply` names the label `module.labels.github_issue_label.bug` in its
stage 2 scenarios; main's and this provider's resource is `github_label`, so 9b should rename
those addresses (this change doesn't touch `stage-apply`).

## Capabilities

### New Capabilities

- `github-provider`: Tackler's own GitHub provider as OpenTofu sees it: how it is installed,
  its `github_label` resource, what it reads and writes on the GitHub API, how it treats a
  plan made from the state alone, tokens, renames, labels it doesn't manage, and refusals.

### Modified Capabilities

None. `object-writes` already covers the provider's Go code (no `PUT`).

## Impact

- New Go code: the provider command and its logic; the first Go dependencies in `go.mod`
  (`hashicorp/terraform-plugin-framework` and `google/go-github`, at the versions the proxy
  lists as latest when applied).
- New behaviour tests that build the provider and run real OpenTofu against the fake GitHub
  API; the fake (`internal/testsupport/githubapi`) learns labels and issues.
- `docs/design.md`, `CLAUDE.md` (commands, layout, dependencies), `docs/owner-review.md`
  (A9 option, no import).
