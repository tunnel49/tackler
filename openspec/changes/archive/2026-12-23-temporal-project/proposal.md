## Why

Temporal Cloud groups namespaces in projects, and a service account can be limited to one. Without a
project, Tackler's account there needs a role on the whole account to make Loom's namespace. In a project of
weave's own, a role in that project is enough. Task tunnel49/weave#5.

## What Changes

- `config/weave/temporal.yaml` names the project weave's namespaces are in, by ID. A plan without one fails:
  the provider would put the namespace in the account's default project.
- Tackler's account at Temporal is scoped to that project, with the role Project Admin. It and the project
  are made by hand, once, since making a project takes a role on the account.
- Decision record 0002 says so, with what it rests on.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `temporal-cloud`: the namespace is in weave's project.

## Impact

- `tofu/3-weave/main.tf`, `config/weave/temporal.yaml`, `docs/`.
- Live: nothing by itself. `3-weave` hasn't been applied yet; its first Apply makes the namespace in the
  project.
