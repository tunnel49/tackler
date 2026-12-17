# Inputs, set by the stage command at Plan and Apply from its settings (the repository variables
# the bootstrap program prints).

variable "state_bucket" {
  description = "The state bucket's name, where stage 1 hands its values on."
  type        = string
}

variable "billing_account" {
  description = "The billing account each unit's projects are linked to."
  type        = string
}
