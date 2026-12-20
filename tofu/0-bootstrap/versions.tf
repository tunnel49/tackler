# Stage 0, bootstrap: who may do what in Google Cloud (docs/design.md, Access and Stage 0).
# Planned as iac-org-ro, applied as iac-org-rw, its state in iac-org-state (state-place.json;
# cmd/stage).
terraform {
  required_version = "~> 1.13"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "8.12.0" # exact: the provider runs with organization-wide power, so a new version comes in by PR
    }
    random = {
      source  = "hashicorp/random"
      version = "3.9.1" # main's and stage 2's
    }
  }

  # Bucket from `stage` (-backend-config). Credentials: the stage's access token in
  # GOOGLE_OAUTH_ACCESS_TOKEN, set by `stage`.
  backend "gcs" {
    prefix = "0-bootstrap"
  }

  # The key and method come from TF_ENCRYPTION, which `stage` sets (key provider and method
  # both named "stage", the stage's state key in Cloud KMS).
  encryption {
    state {
      enforced = true
    }
    plan {
      enforced = true
    }
  }
}

# No credentials here: the provider reads GOOGLE_OAUTH_ACCESS_TOKEN, minted by `stage` for this
# stage's service account.
provider "google" {
  # Every object that takes labels is marked as stage 0's (docs/design.md, Marking what Tackler
  # manages).
  default_labels = { managed-by = "tackler", tackler-stage = "0-bootstrap" }
}
