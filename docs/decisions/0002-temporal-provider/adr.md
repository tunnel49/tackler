# Tackler sets up Temporal Cloud with Temporal's own provider

**Decided:** namespaces and service accounts at Temporal Cloud are made with
[`temporalio/temporalcloud`](https://github.com/temporalio/terraform-provider-temporalcloud),
in the stage of the application that uses them ([0003](../0003-stage-per-application/adr.md)).

**For your change**
- Don't make an API key with it: the key would be in the state. Make it in Temporal's console and paste
  it into Secret Manager.
- Tackler's own key is in the secret `temporal-admin-key`. Only Apply reads it, so Plan can't see what
  is live at Temporal.
- Give a service account access to one namespace (`namespace_scoped_access`). One with access to the
  account can't be made with Tackler's role.
- While Tackler's key is missing or expired, a stage that uses it can't be applied.

**Turned down**
- Setting it up by hand: nobody would see a change, or could undo it from the repo.
- A provider or API calls of our own: Temporal's provider has what we need.

**Look again when** Temporal Cloud accepts a sign-in without a stored key.

**Evidence:** 2026-12-23, from its source, its documentation and plans without a live account.
[What was tried](evidence.md)
