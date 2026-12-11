# Setting up tackler

Everything here is done in GitHub's web UI or by running a workflow. Order matters only where
a step names an earlier one.

## 1. The repo

1. Create **tunnel49/tackler**: New repository, owner `tunnel49`, **Private**, and nothing
   else ticked (no README, no .gitignore, no license), so the skeleton can be pushed as the
   first commit with its orphan `state` branch.
2. Settings → Rules → Rulesets → New branch ruleset:
   - `tackler-main`, target `main`: require a pull request, require status check `ci`, block
     force pushes and deletion.
   - `tackler-state`, target `state`: block force pushes and deletion (no PR rule: the apply
     job pushes there).

## 2. The Apps

Five manifests in `apps/`: `readonly`, `repos`, `labels`, `planning` (and later `org`). Create
each the way loom's Apps are created: from loom's bootstrap page, then loom's
"Setup · Create an App" workflow. That needs one change in loom first (app-setup also accepts
`tunnel49-tackler-<module>` and stores the key in tackler's environment, see below).

Install every App on **all repositories** of `tunnel49`.

## 3. Environments (Settings → Environments)

| Environment | Deployment branches | Reviewers | Variables | Secrets |
|---|---|---|---|---|
| `plan` | `main` only | none | `APP_CLIENT_ID` (readonly App) | `APP_PRIVATE_KEY` (readonly App), `STATE_PASSPHRASE` |
| `apply` | `main` only | the owner | `REPOS_CLIENT_ID`, `LABELS_CLIENT_ID`, `PLANNING_CLIENT_ID` | `REPOS_PRIVATE_KEY`, `LABELS_PRIVATE_KEY`, `PLANNING_PRIVATE_KEY`, `STATE_PASSPHRASE` |

`STATE_PASSPHRASE`: 32 or more letters, digits, `-` or `_`, the same value in both
environments. Generate it in a password manager and keep a copy there: without it the state
can't be read (it can be rebuilt with imports, design.md).

## 4. First run

Actions → **Setup · Plan and apply** → Run workflow. The Plan job's summary shows one change
(the `tackler:smoke` label on this repo). Open **Review deployments**, approve **apply**. Then
the `state` branch has a new commit and the label exists. Delete the label from
`config/labels.yaml` in a PR to see a planned removal.

## Change needed in loom

loom's app-setup derives the flow from the App name `tunnel49-loom-<flow>`, reads
`apps/<flow>.json` from loom and stores `APP_CLIENT_ID` / `APP_PRIVATE_KEY` in loom's
environment `<flow>`. For tackler it needs to: accept `tunnel49-tackler-<module>`, read the
manifest from tackler, and store the key in tackler's `apply` environment as
`<MODULE>_CLIENT_ID` / `<MODULE>_PRIVATE_KEY` (or in `plan` as `APP_*` for `readonly`). Its App
then needs Environments and Secrets write on tackler too.
