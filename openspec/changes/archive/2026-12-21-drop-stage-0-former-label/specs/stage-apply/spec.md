## REMOVED Requirements

### Requirement: Apply finds stage 0's key under its former label until it is relabelled
**Reason**: Stage 0's Apply has relabelled the key; no key carries the former label.
**Migration**: None. Apply finds stage 0's key by `tackler-role=state-0-org-setup`, as Plan does.
