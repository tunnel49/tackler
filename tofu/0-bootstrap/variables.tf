# Stage 0's inputs: everything it needs to know about objects that exist already, so that
# planning it reads nothing live (docs/design.md, Stage 0). None is secret. How they reach Plan
# and Apply is request 6.

variable "seed_project" {
  description = "Project ID of the seed project, t49-<6>."
  type        = string
}

variable "seed_project_number" {
  description = "Project number of the seed project (the identity pool is named by it)."
  type        = string
}

variable "state_bucket" {
  description = "The state bucket's name, t49-tackler-state-<6>."
  type        = string
}

variable "kms_key_ring" {
  description = "The key ring, projects/<seed>/locations/<location>/keyRings/t49-<6>."
  type        = string
}

variable "state_keys" {
  description = "Each stage's state key name, by stage directory (0-bootstrap, 1-resman, 2-workloads)."
  type        = map(string)
  validation {
    condition     = alltrue([for name in values(var.state_keys) : can(regex("^t49-[a-z0-9]{6}$", name))])
    error_message = "state_keys: every key name is opaque, t49-<6 lowercase letters or digits>."
  }
}

variable "app_keys" {
  description = "Each GitHub App's key name, by App role (readonly, repos, labels, planning)."
  type        = map(string)
}

variable "repo" {
  description = "The only repository whose runs Google trusts."
  type        = string
  default     = "tunnel49/tackler"
}

variable "repo_id" {
  description = "That repository's numeric ID (github.repository_id), so a repository made later under the same name is not trusted."
  type        = string
}

variable "owner_id" {
  description = "The repository owner's numeric ID (github.repository_owner_id), so the repository moved to another owner is not trusted."
  type        = string
}

variable "org_id" {
  description = "The organization's ID."
  type        = string
}

variable "billing_account" {
  description = "The billing account's ID."
  type        = string
}

variable "units_folder" {
  description = "The units folder's ID, without folders/."
  type        = string
}

variable "location" {
  description = "Region for everything regional. The org policy allows EU locations only."
  type        = string
  default     = "europe-north1"
}
