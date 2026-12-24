# An App is installed on all repositories, unless the installation is a limit

**Decided:** a GitHub App is installed on all repositories, so a new one has it from the start. An App that
is allowed something where it is installed, such as skipping the approval, is on selected repositories, and
Tackler keeps that list in `config/github/`.

**For your change**
- Ask what the App could do in a repository it isn't meant for. If a rule or its own sign-in already stops it,
  install it on all.
- `tunnel49-loom-merge` is on selected repositories, never loom or tackler
  ([weave#38](https://github.com/tunnel49/weave/issues/38)).
- Tackler adds and removes a repository with GitHub's repository permission `installation_repositories`. That
  isn't an organization permission, so [0005](../0005-no-app-with-organization-admin/adr.md) holds.
- GitHub doesn't show Tackler what another App's installation holds. A change by hand isn't noticed.

**Turned down**
- A list for every App: a line for each new repository, which stops nothing for an App that skips no rule.
- The merging App on all repositories: only our own list would keep it out of loom and tackler.
- Changes by the signed-in owner ([tackler#260](https://github.com/tunnel49/tackler/issues/260)): no longer
  needed for this.

**Look again when** the first Apply of such a list is refused, or GitHub lets a rule name the Apps of a
repository.

**Evidence:** 2026-12-23, from GitHub's documentation, not tried live. The ways are compared in
[tackler#383](https://github.com/tunnel49/tackler/issues/383).
