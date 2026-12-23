# Evidence for 0002: Temporal's own provider

Open this only to question [the decision](adr.md). Checked on 2026-12-23 with provider 1.13.0, its
newest release, and OpenTofu 1.13.11.

## Tried
- It installs from OpenTofu's registry, with hashes for the lock file.
- `tofu plan -refresh=false` works for a new namespace and a service account with the placeholder `none`
  as the key. An empty key is refused.
- While a namespace is new, the plan warns `Unable to Validate Regions`, because the placeholder can't
  ask Temporal for its regions. From the source: it asks only when the regions change, so the warning
  goes away once the namespace exists.

## Read in its source and documentation
- `temporalcloud_apikey` keeps the key in the state and can't be imported. Namespaces and service
  accounts can be imported by ID.
- Temporal says it
  [doesn't maintain](https://docs.temporal.io/production-deployment/cloud/terraform-provider) the
  listing in OpenTofu's registry.
- [Roles](https://docs.temporal.io/cloud/manage-access/permissions-reference): Project Admin may make
  namespaces in its project and is Namespace Admin on all of them, and a Namespace Admin may make service
  accounts scoped to that namespace. Project Write and Contribute may make namespaces, but no service
  accounts. Making a project takes the account role Developer or higher.
- A service account's [project](https://docs.temporal.io/cloud/projects) can't be changed later. Projects are
  in public preview, and on for new accounts.
- The provider has `project_id` on a namespace. For namespaces and scoped accounts it asks for nothing of
  the account but the list of regions, and a refusal there is a warning.
- An API key lasts at most two years.
- No way was found to sign in with a workload identity instead of a key.
- The page on [API keys](https://docs.temporal.io/cloud/api-keys) says a Namespace Admin may make keys for the
  namespace-scoped accounts they administer. The permissions reference lists `CreateApiKey` under every role on
  the account, from Read-Only up, and not under the roles on a project.

## Seen live, 2026-12-23
- A service account scoped to the project, Project Admin and without a role on the account, made the namespace and
  `loom-build`, but got `403 request unauthorized` when it asked for `loom-build`'s key
  ([Apply](https://github.com/tunnel49/tackler/actions/runs/51374983989)).
- An account-level one with Read-Only and Project Admin made the key with the same code
  ([Apply](https://github.com/tunnel49/tackler/actions/runs/51378665869)).
