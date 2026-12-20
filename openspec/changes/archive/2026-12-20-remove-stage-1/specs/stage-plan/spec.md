## REMOVED Requirements

### Requirement: Stage 1 is not planned before stage 0 has handed on
**Reason**: Stage 1 (`1-resman`) is gone from the code (tackler#175): stage 0 holds the unit
folders and the project factory reads them from stage 0.
**Migration**: The project factory's check of stage 0's handed-on object ("Stage 2 is not
planned before stage 0 has handed on") covers the one stage that reads it.
