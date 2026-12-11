# Root 1, resman: the folder for each unit and what root 2 may do there (FAST stage 1).
# Runs as tackler-resman-ro / -rw, which have power only inside folder `units`.
terraform {
  required_version = "~> 1.12"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 7.0"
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
  default_labels = { managed-by = "tackler" }
}
