# Root 1, resman: the folder for each unit and what root 2 may do there (FAST stage 1).
# Runs as tackler-resman-ro / -rw, which have power only inside folder `units`.
terraform {
  required_version = "~> 1.13"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "8.12.0" # exact, as in 0-bootstrap
    }
  }

  backend "gcs" {
    prefix = "1-resman"
  }

  encryption {
    state {
      enforced = true
    }
    plan {
      enforced = true
    }
  }
}

provider "google" {
  # Labelling policy (docs/design.md, Marking what Tackler manages).
  default_labels = { managed-by = "tackler", tackler-root = "1-resman" }
}
