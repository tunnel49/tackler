# Stage 2, project-factory: the units' projects, FAST's stage 2-project-factory (FAST v61.0.0;
# tackler#171). It holds no object yet: the unit projects move here from 2-workloads next.
terraform {
  required_version = "~> 1.13"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "8.12.0" # exact, as stage 0's: a new version comes in by PR
    }
  }

  # Bucket from `stage` (-backend-config). Credentials: the stage's access token in
  # GOOGLE_OAUTH_ACCESS_TOKEN, set by `stage`.
  backend "gcs" {
    prefix = "2-project-factory"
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
