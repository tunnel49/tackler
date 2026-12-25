## REMOVED Requirements

### Requirement: Repositories have no wiki, every merge method and no auto-merge
**Reason**: loom gets auto-merge.
**Migration**: replaced by "Repositories have no wiki and every merge method, and only loom has auto-merge".

## ADDED Requirements

### Requirement: Repositories have no wiki and every merge method, and only loom has auto-merge
On every repository that `config/github/repos.yaml` lists, stage 2 SHALL plan the wiki off, and
squash, merge and rebase merges allowed. It SHALL plan auto-merge on for loom, whose `main` has a
merge queue, and off for the others.

#### Scenario: Every repository has no wiki and every merge method, and only loom has auto-merge
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom`, `temple` and `weave` each have `has_wiki` false, and `allow_squash_merge`, `allow_merge_commit` and `allow_rebase_merge` true
- **AND** `allow_auto_merge` is true for `loom` and false for `tackler`, `temple` and `weave`
