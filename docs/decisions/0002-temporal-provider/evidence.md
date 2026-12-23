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
- The [role Developer](https://docs.temporal.io/cloud/manage-access/permissions-reference) may create
  namespaces and becomes admin of those it creates. An admin of a namespace may make service accounts
  scoped to it. Other service accounts take the role Global Admin.
- An API key lasts at most two years.
- No way was found to sign in with a workload identity instead of a key.

## Not tested
- Anything against a live account: that Developer is enough, and that a second plan shows no change.
