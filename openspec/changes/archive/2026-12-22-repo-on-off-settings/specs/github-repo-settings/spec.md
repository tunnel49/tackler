## ADDED Requirements

### Requirement: Repositories have no wiki, every merge method and no auto-merge
On every repository that `config/github/repos.yaml` lists, stage 2 SHALL plan the wiki off,
squash, merge and rebase merges allowed, and auto-merge off.

#### Scenario: Every repository has no wiki, every merge method and no auto-merge
- **WHEN** stage 2 is planned with the test inputs and the repository's `config/github/repos.yaml`
- **THEN** the settings planned for `tackler`, `loom` and `temple` each have `has_wiki` and `allow_auto_merge` false, and `allow_squash_merge`, `allow_merge_commit` and `allow_rebase_merge` true
