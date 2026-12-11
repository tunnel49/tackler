# All set by the workflow from repository variables (docs/bootstrap.md, step 6). None is secret.

variable "org_id" {
  description = "Organization ID (GCP_ORG_ID)."
  type        = string
}

variable "billing_account" {
  description = "Billing account ID (GCP_BILLING_ACCOUNT)."
  type        = string
}

variable "seed_project" {
  description = "Project ID of t49-seed (GCP_SEED_PROJECT)."
  type        = string
}

variable "foundation_folder" {
  description = "Folder ID of foundation, without folders/ (GCP_FOUNDATION_FOLDER)."
  type        = string
}

variable "units_folder" {
  description = "Folder ID of units, without folders/ (GCP_UNITS_FOLDER)."
  type        = string
}

variable "state_bucket" {
  description = "State bucket name (GCP_STATE_BUCKET)."
  type        = string
}

variable "kms_key_ring" {
  description = "The KMS key ring, projects/…/locations/…/keyRings/<opaque name> (GCP_KMS_KEYRING)."
  type        = string
}

variable "bootstrap_state_key" {
  description = "Name of this root's own state key, made by the bootstrap program; cmd/root finds it by label and passes it in."
  type        = string
}

variable "repo" {
  description = "The only repository whose runs Google trusts."
  type        = string
  default     = "tunnel49/tackler"
}

variable "alert_email" {
  description = "Where Google's security, billing and outage mail goes (repository variable GCP_ALERT_EMAIL; config/gcp/org.yaml, contacts)."
  type        = string
  validation {
    condition     = can(regex("^[^@\\s]+@[^@\\s]+\\.[^@\\s]+$", var.alert_email))
    error_message = "Set repository variable GCP_ALERT_EMAIL to an email address (docs/bootstrap.md, step 6)."
  }
}

variable "repo_id" {
  description = "That repository's numeric ID (github.repository_id), so a repository made later under the same name is not trusted."
  type        = string
}

variable "owner_id" {
  description = "The repository owner's numeric ID (github.repository_owner_id), so the repository moved to another owner is not trusted."
  type        = string
}

variable "location" {
  description = "Region for everything regional. The org policy allows EU locations only."
  type        = string
  default     = "europe-north1"
}
