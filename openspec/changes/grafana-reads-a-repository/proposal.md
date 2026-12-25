## Why

The dashboards for our Grafana are files in weave's repository, so that a change of one is reviewed and can be taken back. Grafana can read
them from there by itself, but someone has to tell it to. Its own pages can't: they insist on a GitHub token even for a public
repository, and what is set there by hand is written down nowhere. Its API takes the setting without a token.

Task: [tackler#424](https://github.com/tunnel49/tackler/issues/424), part of
[weave#52](https://github.com/tunnel49/weave/issues/52).

## What Changes

- A new command, `grafana-repository`, tells a stack's Grafana to read dashboards from a folder of a public GitHub repository. It waits until
  Grafana has read them once.
- It signs in with a service account that it makes for itself and deletes before it ends.

## Limits to hold to

- **The command** is `cmd/grafana-repository`, which only calls `Main` of a package in `internal/`, as `cmd/grafana-key` does. What it has in
  common with that one is written once. Its flags are `-stack` (the stack's name, such as `tunnel49`), `-stack-id` (such as `1978734`),
  `-name` (such as `weave`), `-title`, `-url`, `-branch` and `-path`. It takes Tackler's key from `TF_VAR_token_grafana`.
- **The sign-in** is made with Tackler's key as bearer token, at `https://www.grafana.com/api/`. Tests give another address in
  `GRAFANA_CLOUD_API_URL`. For this command it stands for that address, without the `v1/` that `grafana-key` has.
  - `POST instances/<stack>/api/serviceaccounts` with `name` and `role` (`Admin`, which setting up a repository needs) answers with `id`. The name
    ends with the time in UTC, to the second, since a name can't be used twice.
  - `POST instances/<stack>/api/serviceaccounts/<id>/tokens` with `name` and `secondsToLive` (600) answers with `key`.
  - `DELETE instances/<stack>/api/serviceaccounts/<id>` takes the account away, and its token with it.
- **The repository** is an object in the stack's own Grafana, at `https://<stack>.grafana.net` (tests give another address in `GRAFANA_URL`), with the
  service account's token as bearer token. Its path is
  `/apis/provisioning.grafana.app/v0alpha1/namespaces/stacks-<stack ID>/repositories`.
  - `POST` there makes it, and answers 409 when it exists. Then `PATCH <path>/<name>` with the content type `application/merge-patch+json` changes
    it. Never a `PUT`.
  - Its body: `apiVersion` `provisioning.grafana.app/v0alpha1`, `kind` `Repository`, `metadata.name`, and `spec` with `title`, `type` `github`,
    `workflows` `[]` (Grafana never writes to the repository), `sync` (`enabled` true, `target` `folder`, `intervalSeconds` 60) and `github` (`url`,
    `branch`, `path`).
- **Whether it was read** shows in `GET <path>/<name>`, once `status.observedGeneration` equals `metadata.generation`. `status.health.healthy` is
  false when Grafana can't reach the repository, with the reasons in `status.health.message`. `status.sync.state` ends as `success`, `warning` or
  `error`, with the reasons in `status.sync.message`. Both messages are lists.
- `config/` and `tofu/` stay as they are, so no Apply behaves differently yet.

## Capabilities

### Modified Capabilities

- `grafana-cloud`: adds "Grafana is told which repository holds its dashboards", "A repository Grafana can't read fails the program" and
  "The sign-in to our Grafana doesn't outlive the program".

## Impact

- `cmd/`, `internal/` and `docs/design.md`. Nothing changes live.
- Decision record: [0011](../../../docs/decisions/0011-grafana-reads-dashboards-from-git/adr.md).
- Using it is OpenTofu, and a Task of its own.
