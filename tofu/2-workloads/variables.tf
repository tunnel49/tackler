# Stage 2's inputs: the settings it declares, from the stage command, and one token per module.

variable "owner" {
  description = "The GitHub organization whose repositories stage 2 manages."
  type        = string
}

# Ephemeral: never written to the plan or the state, so Plan passes the placeholder none and
# Apply the labels module's own write token to the same sealed plan.
variable "token_labels" {
  description = "Token for the labels module: none at Plan, the labels App's token at Apply."
  type        = string
  sensitive   = true
  ephemeral   = true
}

variable "token_gandi" {
  description = "Gandi token for the dns module: none at Plan, the Gandi read or write token at Apply."
  type        = string
  sensitive   = true
  ephemeral   = true
}

variable "state_bucket" {
  description = "The state bucket's name, where stage 1 hands its values on."
  type        = string
}

variable "billing_account" {
  description = "The billing account each unit's projects are linked to."
  type        = string
}
