# Stage 3, 3-weave: what the application weave has outside Google Cloud and GitHub, today at Temporal
# Cloud and Grafana Cloud (docs/design.md, Stage 3). An application gets a stage of its own, so that its Apply touches
# nothing of another's.
terraform {
  required_version = "~> 1.13"

  required_providers {
    temporalcloud = {
      source  = "temporalio/temporalcloud"
      version = "1.13.0" # exact: a new version comes in by PR
    }
    grafana = {
      source  = "grafana/grafana"
      version = "5.3.0" # exact: a new version comes in by PR
    }
  }

  # Bucket from `stage` (-backend-config). Credentials: the stage's access token in
  # GOOGLE_OAUTH_ACCESS_TOKEN, set by `stage`.
  backend "gcs" {
    prefix = "3-weave"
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
