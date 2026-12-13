# Stage 0's inputs: everything it needs to know about objects that exist already, so that
# planning it reads nothing live (docs/design.md, Stage 0). None is secret. All come from the
# stage command at Plan and Apply: state_keys and app_keys from the key ring (each key found by
# its label); seed_project, seed_project_number, state_bucket, kms_key_ring, org_id and
# billing_account from its settings (the repository variables the bootstrap program prints);
# repo_id and owner_id from the runner's GITHUB_REPOSITORY_ID and GITHUB_REPOSITORY_OWNER_ID.
# repo and location keep their defaults.

variable "seed_project" {
  description = "Project ID of the seed project, t49-<6>."
  type        = string
  validation {
    condition     = can(regex("^t49-[a-z0-9]{6}$", var.seed_project))
    error_message = "seed_project: the seed project ID is opaque, t49-<6 lowercase letters or digits>."
  }
}

variable "seed_project_number" {
  description = "Project number of the seed project (the identity pool is named by it)."
  type        = string
  validation {
    condition     = can(regex("^[0-9]+$", var.seed_project_number))
    error_message = "seed_project_number: the seed project number is digits only."
  }
}

variable "state_bucket" {
  description = "The state bucket's name, t49-tackler-state-<6>."
  type        = string
  validation {
    condition     = can(regex("^t49-tackler-state-[a-z0-9]{6}$", var.state_bucket))
    error_message = "state_bucket: the state bucket is t49-tackler-state-<6 lowercase letters or digits>."
  }
}

variable "kms_key_ring" {
  description = "The key ring, projects/<seed>/locations/<location>/keyRings/t49-<6>."
  type        = string
  validation {
    condition     = can(regex("^projects/${var.seed_project}/locations/${var.location}/keyRings/t49-[a-z0-9]{6}$", var.kms_key_ring))
    error_message = "kms_key_ring: the key ring is projects/<seed_project>/locations/<location>/keyRings/t49-<6 lowercase letters or digits>."
  }
}

variable "state_keys" {
  description = "Each stage's state key name, by stage directory (0-bootstrap, 1-resman, 2-workloads)."
  type        = map(string)
  validation {
    condition     = alltrue([for name in values(var.state_keys) : can(regex("^t49-[a-z0-9]{6}$", name))])
    error_message = "state_keys: every key name is opaque, t49-<6 lowercase letters or digits>."
  }
  validation {
    condition     = setunion(keys(var.state_keys), ["0-bootstrap", "1-resman", "2-workloads"]) == toset(keys(var.state_keys)) && length(var.state_keys) == 3
    error_message = "state_keys: name exactly the stages 0-bootstrap, 1-resman and 2-workloads."
  }
}

variable "app_keys" {
  description = "Each GitHub App's key name, by App role (readonly, repos, labels, planning)."
  type        = map(string)
  validation {
    condition     = setunion(keys(var.app_keys), ["readonly", "repos", "labels", "planning"]) == toset(keys(var.app_keys)) && length(var.app_keys) == 4
    error_message = "app_keys: name exactly the Apps readonly, repos, labels and planning."
  }
  validation {
    condition     = alltrue([for name in values(var.app_keys) : can(regex("^t49-[a-z0-9]{6}$", name))])
    error_message = "app_keys: every key name is opaque, t49-<6 lowercase letters or digits>."
  }
}

variable "repo" {
  description = "The only repository whose runs Google trusts."
  type        = string
  default     = "tunnel49/tackler"
}

variable "repo_id" {
  description = "That repository's numeric ID (github.repository_id), so a repository made later under the same name is not trusted."
  type        = string
  validation {
    condition     = can(regex("^[0-9]+$", var.repo_id))
    error_message = "repo_id: the repository ID is digits only."
  }
}

variable "owner_id" {
  description = "The repository owner's numeric ID (github.repository_owner_id), so the repository moved to another owner is not trusted."
  type        = string
  validation {
    condition     = can(regex("^[0-9]+$", var.owner_id))
    error_message = "owner_id: the owner ID is digits only."
  }
}

variable "org_id" {
  description = "The organization's ID."
  type        = string
  validation {
    condition     = can(regex("^[0-9]+$", var.org_id))
    error_message = "org_id: the organization ID is digits only, without organizations/."
  }
}

variable "billing_account" {
  description = "The billing account's ID."
  type        = string
  validation {
    condition     = can(regex("^[0-9A-F]{6}-[0-9A-F]{6}-[0-9A-F]{6}$", var.billing_account))
    error_message = "billing_account: the billing account ID is XXXXXX-XXXXXX-XXXXXX (digits and capitals A to F)."
  }
}

variable "location" {
  description = "Region for everything regional. The org policy allows EU locations only."
  type        = string
  default     = "europe-north1"
}

# The address that gets Google's security, billing and outage mail (essential contacts), from
# the setting ALERT_EMAIL. Sensitive: a personal address stays out of plans and logs. No value
# by default: a first run limited to bootstrap.targets needs none (design.md of
# stage-0-organization-baseline, Decision 2).
variable "alert_email" {
  description = "The essential contacts' address."
  type        = string
  sensitive   = true
  default     = null
}

# The console image's digest (sha256:<64 hex>), built from the checkout by build-console. The
# stage command gives it once the image repository is in the stage's state, and "" before: the
# service waits for its repository (design.md of console-sign-in, Decision 5).
variable "console_image" {
  description = "Digest of the console's image, or \"\" while its repository doesn't exist yet."
  type        = string
  default     = ""
  validation {
    condition     = var.console_image == "" || can(regex("^sha256:[0-9a-f]{64}$", var.console_image))
    error_message = "console_image: the console image is named by its digest, sha256:<64 lowercase hex digits>."
  }
}
