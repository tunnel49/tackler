## REMOVED Requirements

### Requirement: The dns module holds only the Gandi credential
**Reason**: Stage 2 manages nothing at Gandi until DNS is needed again.
**Migration**: None: no DNS record was ever managed (the configuration was empty). DNS comes back through Cloud DNS (tackler#101).

