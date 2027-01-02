## REMOVED Requirements

### Requirement: Repositories have no wiki and every merge method, and only loom and dialekt have auto-merge
**Reason**: weave gets auto-merge too.
**Migration**: replaced by "Repositories have no wiki and every merge method, and only loom, dialekt and weave have auto-merge".

## ADDED Requirements

### Requirement: Repositories have no wiki and every merge method, and only loom, dialekt and weave have auto-merge
On every repository that `config/github/repos.yaml` lists, stage 2 SHALL plan the wiki off, and
squash, merge and rebase merges allowed. It SHALL plan auto-merge on for loom, dialekt and weave,
where behaviour tests have to pass before a merge, and off for the others.

#### Scenario: Every repository has no wiki and every merge method, and only loom, dialekt and weave have auto-merge
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom`, `temple`, `weave`, `starling`, `dialekt` and `samples` each have `has_wiki` false, and `allow_squash_merge`, `allow_merge_commit` and `allow_rebase_merge` true
- **AND** `allow_auto_merge` is true for `loom`, `dialekt` and `weave`, and false for `tackler`, `temple`, `starling` and `samples`
