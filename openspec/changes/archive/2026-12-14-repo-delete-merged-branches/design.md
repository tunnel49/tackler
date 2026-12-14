## Context

Specs `github-provider` and `github-repo-settings` fix what this change does. Three choices
they rest on are recorded here, with one risk; the code's shape comes out of TDD.

## Decisions

1. **Settings are set on an existing repository, not adopted.** The rebuild adopts nothing
   (`import` fails; adopting waits for tackler#48). A repository's setting is an attribute, not
   an object Tackler could destroy, so `github_repository_settings` is created by writing the
   setting on the repository, with no import. Alternative: a `github_repository` resource that
   would need the repositories imported first; that waits for the adopt mode.

2. **Destroy writes nothing.** Taking a repository out of `config/github/repos.yaml` only drops
   it from the state. Alternative: setting it back to GitHub's default (off), rejected: a
   configuration removal would then change how a repository behaves, and could undo what loom's
   repo-setup set on `loom` and `temple`. The same holds for the old repository on a replace.

3. **One `PATCH` of the repository holding only the configured field.** GitHub's repository
   update takes partial bodies; the provider sends only `delete_branch_on_merge`, never a whole
   repository (spec `object-writes`). A `PATCH` to a repository that doesn't exist answers 404,
   so creating never makes a repository.

## Risks / Trade-offs

- [Merge settings are hidden from Tackler's Apps] GitHub shows merge-related settings,
  `delete_branch_on_merge` among them, only to a token with `contents: read` and
  `contents: write` ("Get a repository", REST docs). The readonly App and the repos App hold
  no contents permission, and giving it would let them change code. So a read that gets no
  `delete_branch_on_merge` keeps the state's value: Plan can't see a change made by hand on
  GitHub, but every create and update still writes the setting (updating a repository needs
  only `administration: write`). Spec scenario "Settings GitHub doesn't show are kept as
  recorded". Seeing drift would need a contents permission; not taken.
- [Two writers] loom's repo-setup still sets the same setting on `loom` and `temple`; the values
  agree, so nothing flaps. Removing it from repo-setup is loom's work, not this change.
- [App installation] The repos App must be installed on `tackler`, `loom` and `temple`; Apply's
  existing credential checks stop with GitHub's message when it isn't.
