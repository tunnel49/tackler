## Context

GitHub has who may open issues only in its GraphQL API: `Repository.issueCreationPolicy` (`ALL`,
`COLLABORATORS_ONLY`), changed by `updateRepository`. The REST repository neither shows nor takes
it. loom's repo-setup reads it with an App that holds Administration read (its logs of
2026-12-22) and changes it with Administration write; Tackler's read-only and repos Apps hold the
same.

## Decisions

1. **The setting stays in `github_repository_settings`**, though it takes a request of its own:
   to whoever writes `repos.yaml` it is one more repository setting. A separate resource would
   split one repository's settings over two addresses.
2. **Values as REST spells its twin** (`collaborators_only`), given to GraphQL in capitals.
3. **Extra requests only where the policy is managed.** A read asks GraphQL only when the state
   records a policy; a write asks for the repository's node ID, then sends one `updateRepository`
   holding the ID and the policy, after the `PATCH` of the other settings (none when they don't
   change). If the second write fails the state keeps what it had, and the next apply sends both
   again, which changes nothing twice.
4. **A policy GitHub answers with null keeps the recorded value**, as a hidden merge setting does;
   an error GitHub gives fails the read with its message.
