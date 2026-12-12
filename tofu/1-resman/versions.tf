# Stage 1, resman: one folder for each unit inside the folder units (docs/design.md, Stage 1).
terraform {
  required_version = "~> 1.13"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "8.12.0" # exact, as stage 0's: a new version comes in by PR
    }
  }
}
