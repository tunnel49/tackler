# Inputs, set by the stage command at Plan and Apply from its settings (the repository variables
# the bootstrap program prints), outputs_bucket from the bucket it finds by its label.

variable "outputs_bucket" {
  description = "FAST's iac-outputs' name, where stage 0 hands its values on (found by its tackler-role label)."
  type        = string
}

variable "billing_account" {
  description = "The billing account each unit's projects are linked to."
  type        = string
}
