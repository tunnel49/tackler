terraform {
  required_version = "~> 1.12"

  required_providers {
    # Our own provider, built from provider/ and loaded from a filesystem mirror (no registry).
    # It is the only provider that talks to GitHub here (docs/design.md).
    tackler = {
      source  = "tunnel49.local/tunnel49/tackler"
      version = "0.0.1"
    }
    # Gandi LiveDNS (community provider). Other systems may use their own providers; GitHub
    # is only ever managed by ours (loom#137).
    gandi = {
      source  = "go-gandi/gandi"
      version = "~> 2.3"
    }
  }

  # State lives in a Cloud Storage bucket in t49-seed (docs/design.md, State). The workflow
  # passes the bucket: tofu init -backend-config="bucket=$GCP_STATE_BUCKET". Credentials come
  # from the job's Workload Identity login; nothing here is secret.
  backend "gcs" {
    prefix = "tackler"
  }

  # Keys and methods come from TF_ENCRYPTION (.github/actions/encryption). `enforced` makes
  # OpenTofu stop rather than write an unencrypted state or plan when that is missing.
  encryption {
    state {
      enforced = true
    }
    plan {
      enforced = true
    }
  }
}
