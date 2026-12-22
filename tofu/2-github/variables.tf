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

# Ephemeral, as token_labels: none at Plan, the repos App's token at Apply.
variable "token_repos" {
  description = "Token for the repos module: none at Plan, the repos App's token at Apply."
  type        = string
  sensitive   = true
  ephemeral   = true
}

# Ephemeral, as token_labels: none at Plan, the planning App's token at Apply.
variable "token_planning" {
  description = "Token for the planning module: none at Plan, the planning App's token at Apply."
  type        = string
  sensitive   = true
  ephemeral   = true
}

# The sign-in service (signin.tf), in the seed project that stage 0 sets up.
variable "seed_project" {
  description = "The seed project's ID, where stage 0 made the image repository and tackler-web."
  type        = string
}

variable "seed_project_number" {
  description = "The seed project's number: the sign-in service's address is built from it."
  type        = string
}

variable "kms_key_ring" {
  description = "Stage 0's key ring, projects/<seed>/locations/<location>/keyRings/<ring>: the sign-in service tells from it whether each App's key is imported."
  type        = string
}

variable "location" {
  description = "Region of the sign-in service and its image repository: stage 0's location."
  type        = string
  default     = "europe-north1"
}

variable "signin_image" {
  description = "The sign-in image's digest (sha256:<64 hex>), as the image build hands it on."
  type        = string
  validation {
    condition     = can(regex("^sha256:[0-9a-f]{64}$", var.signin_image))
    error_message = "signin_image: the sign-in image is named by its digest only, sha256:<64 lowercase hex digits>."
  }
}
