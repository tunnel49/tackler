## Context

GitHub shows a repository's topics in the repository (`topics`), and changes them only with
`PUT /repos/{owner}/{repo}/topics`, which takes the whole list. GraphQL's `updateTopics` takes the
whole list too. `PATCH` of the repository ignores them.

## Decisions

1. **The configuration holds the whole set.** A topic added by hand shows in the next plan that
   reads GitHub as one to remove. The alternative, managing one topic and reading the others just
   before the write to send them back, would hide those from the plan and could still drop one
   added in between.
2. **`object-writes` names this one `PUT`**, as it does a ruleset's, rather than sending GraphQL's
   whole-list mutation, which the checks wouldn't see.
3. **A set, not a list**: GitHub keeps no order.
4. **A write of its own, only when the topics change**, after the `PATCH` of the other settings.
   If it fails the state keeps what it had, and the next apply sends both again.
5. **No topics is a value**: `[]` means none, and is written; left out means unmanaged.
