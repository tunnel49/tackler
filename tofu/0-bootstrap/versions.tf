# Root 0, bootstrap: the root of trust and the organization baseline (FAST stage 0).
# Runs as tackler-bootstrap-ro (plan) / tackler-bootstrap-rw (apply), the only identity with
# organization-wide power. scripts/gcp-bootstrap.sh creates the minimum by hand once; this root
# adopts it (imports.tf) and owns it from then on. docs/design.md, Roots.
terraform {
  required_version = "~> 1.12"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 7.0"
    }
  }

  # Bucket from the workflow (-backend-config). Credentials: the root's access token in
  # GOOGLE_OAUTH_ACCESS_TOKEN (scripts/root.sh).
  backend "gcs" {
    prefix = "0-bootstrap"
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

# No credentials here: the provider reads GOOGLE_OAUTH_ACCESS_TOKEN, minted for this root's
# service account by scripts/root.sh.
provider "google" {
  default_labels = { managed-by = "tackler" }
}
