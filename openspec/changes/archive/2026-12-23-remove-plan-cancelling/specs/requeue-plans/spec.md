## REMOVED Requirements

### Requirement: Re-run the Plan runs that arrived after the Apply started with `requeue-plans`
**Reason**: a merge to `main` starts no Plan any more, so only a Plan started by hand can hold the group, and Apply waits for it.
**Migration**: none.

### Requirement: requeue-plans checks its settings before any call
**Reason**: a merge to `main` starts no Plan any more, so only a Plan started by hand can hold the group, and Apply waits for it.
**Migration**: none.

### Requirement: GitHub's refusal stops requeue-plans with GitHub's own message
**Reason**: a merge to `main` starts no Plan any more, so only a Plan started by hand can hold the group, and Apply waits for it.
**Migration**: none.
