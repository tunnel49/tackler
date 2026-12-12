# Stage 1's inputs: the settings it declares, from the stage command. None is secret.

variable "state_bucket" {
  description = "The state bucket's name, where stage 0 hands its values on."
  type        = string
}
