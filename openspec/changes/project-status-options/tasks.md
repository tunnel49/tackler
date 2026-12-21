## 1. Status options

- [x] 1.1 Scenario: Options are set on the existing Status field
- [x] 1.2 Scenario: A missing project's options are not set
- [x] 1.3 Scenario: A project without a Status field fails the apply
- [x] 1.4 Scenario: An option the plan didn't show is not removed (not imported; added since the plan)
- [x] 1.5 Scenario: A renamed option keeps its items
- [x] 1.5b Scenario: The options that stay are named by their IDs (object-writes)
- [x] 1.6 Scenario: An option taken out is removed as planned
- [x] 1.7 Scenario: Matching Status options are left as they are
- [x] 1.8 Scenario: An option changed outside Tackler is set back
- [x] 1.9 Scenario: Planning Status options from the state alone makes no request
- [x] 1.10 Scenario: Status options taken out are only forgotten
- [x] 1.11 Scenario: Status options are imported with no change
- [x] 1.12 Scenario: An import of a missing project's options fails
- [x] 1.13 Scenario: A Status options import id that isn't a number fails
- [x] 1.14 Scenario: A refused token for Status options
- [x] 1.15 Scenario: A missing permission for Status options
- [x] 1.16 Scenario: The provider offers its six resources only

## 2. Documentation

- [x] 2.1 Update docs/design.md, docs/owner-review.md and CLAUDE.md's provider line
