variable "state_bucket" {
  description = "State bucket name (GCP_STATE_BUCKET); root 1 leaves outputs/1-resman.json there."
  type        = string
}

variable "billing_account" {
  description = "Billing account ID for unit projects (GCP_BILLING_ACCOUNT)."
  type        = string
}

variable "owner" {
  description = "The GitHub organization (set by the workflow from github.repository_owner)."
  type        = string
}

# One token per module. Ephemeral: never written to the plan or the state, so Plan passes
# read-only tokens and Apply passes its own write tokens to the same saved plan.

variable "token_repos" {
  description = "Token for the repos module: readonly App (plan) or tunnel49-tackler-repos (apply)."
  type        = string
  sensitive   = true
  ephemeral   = true
}

variable "token_labels" {
  description = "Token for the labels module: readonly App (plan) or tunnel49-tackler-labels (apply)."
  type        = string
  sensitive   = true
  ephemeral   = true
}

variable "token_planning" {
  description = "Token for the planning module: readonly App (plan) or tunnel49-tackler-planning (apply)."
  type        = string
  sensitive   = true
  ephemeral   = true
}

variable "token_gandi" {
  description = "Gandi personal access token for the dns module: the read token (plan) or the write token (apply), from Secret Manager."
  type        = string
  sensitive   = true
  ephemeral   = true
}
