## 1. Issue types

- [x] 1.1 Scenario: A missing issue type is created
- [x] 1.2 Scenario: A matching issue type is left as it is
- [x] 1.3 Scenario: An issue type changed outside Tackler is set back (case added: an update GitHub can't carry out fails with GitHub's message)
- [x] 1.4 Scenario: A new name renames the issue type in place
- [x] 1.5 Scenario: An issue type deleted outside Tackler is created again
- [x] 1.6 Scenario: Other issue types are left alone
- [x] 1.7 Scenario: An issue type taken out is only forgotten
- [x] 1.8 Scenario: An issue type is imported with no change
- [x] 1.9 Scenario: An import of a missing issue type fails
- [x] 1.10 Scenario: A refused token for issue types
- [x] 1.11 Scenario: A missing permission for issue types (cases: a refused create; a refused update, as GitHub's GraphQL API refuses it, 200 with a FORBIDDEN error)
- [x] 1.12 Scenario: The provider offers labels, repository settings and issue types only

## 2. Documentation

- [ ] 2.1 Update docs/design.md's provider section, CLAUDE.md's provider line (its resources) and docs/owner-review.md with an entry for Decision 2 (destroy writes nothing)
