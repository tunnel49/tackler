# Root 0, bootstrap: the root of trust and the organization baseline (FAST stage 0).
# Runs as tackler-bootstrap-ro (plan) / tackler-bootstrap-rw (apply), the only identity with
# organization-wide power. cmd/gcp-bootstrap creates the minimum by hand once; this root
# adopts it (imports.tf) and owns it from then on. docs/design.md, Roots.
terraform {
  required_version = "~> 1.12"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "7.46.2" # exact: providers run with org admin, so a new version comes in by PR
    }
    # Random suffixes for project IDs, which are unique across all of Google.
    random = {
      source  = "hashicorp/random"
      version = "3.9.1"  # exact, as above
    }
  }

  # Bucket from the workflow (-backend-config). Credentials: the root's access token in
  # GOOGLE_OAUTH_ACCESS_TOKEN (cmd/root).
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
# service account by cmd/root.
provider "google" {
  # Labelling policy (docs/design.md, Marking what Tackler manages).
  default_labels = { managed-by = "tackler", tackler-root = "0-bootstrap" }
}
