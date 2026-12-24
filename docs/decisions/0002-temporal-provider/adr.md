# Tackler sets up Temporal Cloud with Temporal's own provider

**Decided:** namespaces and service accounts at Temporal Cloud are made with
[`temporalio/temporalcloud`](https://github.com/temporalio/terraform-provider-temporalcloud),
in the stage of the application that uses them ([0003](../0003-stage-per-application/adr.md)). Each
application has a project at Temporal. Tackler's service account for it, `tackler-weave` for weave, is
Read-Only on the account and Project Admin of that project.

**For your change**
- Don't make an API key with it: the key would be in the state. Give the account a `key_secret` in
  `config/weave/temporal.yaml`, and `tofu/3-weave/modules/key` makes the key and puts it there.
- Tackler's own key is in the secret `temporal-admin-key`. Only Apply reads it, so Plan can't see what
  is live at Temporal.
- Give a service account access to one namespace (`namespace_scoped_access`). One with access to the
  account can't be made with Tackler's role.
- Name the project of every namespace. Without it, the provider takes the account's default project.
- A new application's project and Tackler's account in it are made by hand, and its key gets a secret of
  its own.
- While Tackler's key is missing or expired, a stage that uses it can't be applied.

**Turned down**
- Setting it up by hand: nobody would see a change, or could undo it from the repo.
- The account role Developer for Tackler: it may make namespaces and projects in the whole account.
- A service account scoped to the project for Tackler: it has no role on the account, and Temporal then
  refuses to let it make keys.
- The account role Global Admin for Tackler: it may manage every user and project.
- Tackler making the project: that takes the account role Developer or higher.
- A provider or API calls of our own: Temporal's provider has what we need.

**Look again when** Temporal Cloud accepts a sign-in without a stored key, or
if Temporal changes projects, which are in public preview.

**Evidence:** 2026-12-23, from its source, its documentation and the first Applies.
[What was tried](evidence.md)
