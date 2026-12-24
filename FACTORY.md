# Tackler

Tackler manages the tunnel49 organization on Google Cloud and GitHub as code. `main` is live: what is
merged is what the next Apply runs, with organization-wide rights. It is kept as thin as possible on top
of OpenTofu: prefer what OpenTofu already does to new Go code.

## Layout

- `cmd/` holds the commands, thin around the packages in `internal/` that hold the logic.
- `tofu/` holds the OpenTofu stages, applied in this order: `0-org-setup`, `2-project-factory`, `2-github`,
  `3-weave`. `config/` holds their data, `config/github/` for GitHub, `config/gcp/` for Google Cloud and
  `config/weave/` for the application weave, `config/keys/` for the keys only a person can make.
- `cmd/terraform-provider-github` and `internal/githubprovider` are Tackler's own OpenTofu provider.
- `tests/behaviour/` holds the tests of what the commands and stages do, `internal/testsupport/` the fakes
  they use.
- `openspec/specs/` says what all of it does.

## Build and test

`go test ./...`. Tests that need OpenTofu skip themselves when `tofu` isn't on PATH.

## Rules for the code

- Tests never call Google Cloud or GitHub for real. Behaviour tests call a command's `Main` in-process,
  never a built binary, and name their scenario in the comment above: `// Scenario: <name>`.
- The commands use only Go's standard library. Only the provider has dependencies.
- A failure of gcloud, OpenTofu or GitHub is shown with its own message (`internal/annotate`), from
  standard error only: standard output can hold a token or a state.
- Before a step that can't be repeated or undone (a one-time code, a delete), everything that can fail is
  checked first.
- A fix for a failed Plan or Apply comes with a test that reproduces the failure.
- The repo, its logs and import descriptions are public: no secrets in code, config, logs or state.

## Rules that protect live objects

- What can't be made again has `prevent_destroy`: projects, folders, buckets, key rings, keys.
- Nothing deletes from a state bucket by itself: they keep every version of a state and get no lifecycle
  rule. The rest of the live objects are found through the state.
- Renaming an entry in `config/` needs a `moved` block in the stage's `maintenance.tf`, or OpenTofu plans
  to delete the object and make a new one: a renamed label then comes off every issue.
- A `removed` block always says `lifecycle { destroy = false }`: it forgets an object, and the live one
  stays.
- Nothing replaces a whole policy or object, since that drops what others added: grants are
  `google_*_iam_member`, and no code calls `set-iam-policy` or sends a `PUT`. The exceptions are in
  `openspec/specs/object-writes/`.
- A token reaches OpenTofu only as an ephemeral variable, so no plan or state holds it.
- What reads or writes a state on `main` runs in the concurrency group `tackler-state`, which Plan and
  Apply share.
- IDs that are global or permanent (projects, buckets, key rings, keys) are random, `t49-` and six
  characters. The meaning goes in display names and labels. Existing objects keep their names.
