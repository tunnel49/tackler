# Tackler

Tackler manages the tunnel49 organization on Google Cloud and GitHub as code: OpenTofu stages in
`tofu/`, their data in `config/`, and Go programs that plan and apply them. `main` is live: what is
merged is what the next Apply runs, with organization-wide rights.

Tackler is kept as thin as possible on top of OpenTofu: prefer what OpenTofu already does to new Go
code.

## What to know before changing something

- **No agent starts Apply or runs `tofu` against the live setup.** A push starts Plan in Actions, which
  only reads. Tests never call Google Cloud or GitHub for real: they use the fakes in
  `internal/testsupport/`.
- **A plan can be applied only while `main` has exactly the files it was made from.** So a merge voids
  every plan that waits for its Apply, except the merged branch's own when that branch was up to date.
- **Names and layout follow Google's Fabric FAST**, its current release rather than memory.
  `docs/fast.md` lists where Tackler differs on purpose. The main one: IDs that are global or
  permanent (projects, buckets, key rings, keys) are random, `t49-` and six characters, and the
  meaning goes in display names and labels. Existing objects aren't renamed in passing; most can't be.
- **A failure of gcloud, OpenTofu or GitHub is shown with its own message** (`internal/annotate`),
  from standard error only: standard output can hold a token or a state.
- **Before a step that can't be repeated or undone** (a one-time code, a delete), everything that can
  fail is checked first.
- **A failure of a real Plan or Apply gets a test that reproduces it**, with the fix. The fakes were
  written from the same assumptions as the code, so check what the real service answers.
- The commands use only Go's standard library; only the provider has dependencies. New code is Go;
  for script-like pipeline work, Deno (TypeScript) is preferred.
- The repo, its logs and import descriptions are public. No secrets in GitHub, config or state.

## What protects live objects

- **What can't be made again has `prevent_destroy`**: projects, folders, buckets, key rings, keys.
- **Nothing deletes from a state bucket by itself**: they keep every version of a state and get no
  lifecycle rule. The rest of the live objects are found through the state.
- **Renaming an entry in `config/` needs a `moved` block** in `maintenance.tf`, or OpenTofu plans to
  delete the object and make a new one: a renamed label then comes off every issue.
- **A `removed` block always says `lifecycle { destroy = false }`**: it forgets an object, and the live
  one stays.
- **Nothing replaces a whole policy or object**, since that drops what others added: grants are
  `google_*_iam_member`, and no code calls `set-iam-policy` or sends a `PUT` (exceptions:
  `docs/design.md`, "Object writes").
- **A token reaches OpenTofu only as an ephemeral variable**, so no plan or state holds it.
- **What reads or writes a state on `main` runs in the concurrency group `tackler-state`**, which Plan
  and Apply share.

## Checking a change

`go test ./...` (needs `tofu` on PATH) and
`npx -y @fission-ai/openspec@2.3.0 validate --all --strict`.

## Where things are decided

- Behaviour: `openspec/specs/`. It changes only through an OpenSpec change (`openspec/changes/`).
- How it fits together, command by command: `docs/design.md`.
- Pull requests: https://github.com/tunnel49/loom/blob/main/docs/conventions.md
