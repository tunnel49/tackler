## Context

The sealed import flow (spec `stage-import`) compares the object Apply imports with its
committed description and stops on any difference. GitHub leaves merge settings, including
`delete_branch_on_merge`, out of its answer to a token without the contents permissions, which
Tackler's Apps don't hold. For an object already in the state, Read keeps the recorded value
(requirement "A setting GitHub doesn't show keeps its recorded value"). An import has no
recorded value.

## Decisions

### Decision 1: An import that can't see a setting fails

An import of `github_repository_settings` whose answer lacks a setting fails, naming the
setting and the repository.

Alternative: import it as null. Apply's check against the description would then stop with
"the live object differs" on that attribute, which points at the description rather than at
the token, and a plain `tofu import` would record a value nobody read. Failing says what is
wrong where it happens.

Consequence: with today's Apps, repository settings can't be imported. They don't need to be:
`github_repository_settings` never creates anything, so a stage adopts a repository's settings
by declaring the resource, and Create writes them. Importing settings is for a token that can
read them.

### Decision 2: A label's import id is split at the first `/`

Repository names can't hold `/`, so `<repository>/<name>` splits at the first one and the
rest, which may hold more `/`, is the label's name. Same form as the label's `id`.

## Risks / Trade-offs

- [The import of a label reads only the label and, on a 404, the repository] → same requests as
  Read, so no new permission is needed.
