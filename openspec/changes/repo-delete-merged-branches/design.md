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

- [The field may be missing from a read] GitHub may leave `delete_branch_on_merge` out of a
  repository's answer for a token without administration access. Plan reads with the readonly
  App narrowed to `administration: read`. Check GitHub's documentation when applying; if the
  field can be absent, a read without it fails with a message naming the repository rather
  than planning a change (add it to the test list then).
- [Two writers] loom's repo-setup still sets the same setting on `loom` and `temple`; the values
  agree, so nothing flaps. Removing it from repo-setup is loom's work, not this change.
- [App installation] The repos App must be installed on `tackler`, `loom` and `temple`; Apply's
  existing credential checks stop with GitHub's message when it isn't.
