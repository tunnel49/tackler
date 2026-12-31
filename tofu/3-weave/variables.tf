# Ephemeral: never written to the plan or the state.
variable "token_temporal" {
  description = "Tackler's key for Temporal Cloud: `stage` reads it from Secret Manager at Apply, and gives \"none\" at Plan."
  type        = string
  ephemeral   = true
  sensitive   = true
}

# Ephemeral: never written to the plan or the state.
variable "token_grafana" {
  description = "Tackler's key for Grafana Cloud: `stage` reads it from Secret Manager at Apply, and gives \"none\" at Plan."
  type        = string
  ephemeral   = true
  sensitive   = true
}

# Ephemeral: never written to the plan or the state.
variable "token_claude" {
  description = "The key our Grafana starts a Claude thread with: `stage` reads it from Secret Manager at Apply, and gives \"none\" at Plan."
  type        = string
  ephemeral   = true
  sensitive   = true
}
