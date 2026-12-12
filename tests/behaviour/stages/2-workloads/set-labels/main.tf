# A helper module for stage 2's scenarios that plan again with changed labels (such as
# new-colour.tftest.hcl), not stage code: applied between two runs of stage 2, it writes the
# stage copy's config/github/labels.yaml, which stage 2 reads with file(), so the next run of
# the stage sees other labels. It uses only OpenTofu's built-in terraform_data and runs in the
# test's temporary tree (the stage copy is the working directory).

# The scenario file's stand-in provider "github" is offered to every run, this one too, and
# OpenTofu resolves the local name github in this module: it must name Tackler's provider, which
# the harness installs, not hashicorp/github. Likewise gandi, stage 2's go-gandi/gandi. Nothing
# here uses either.
terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
    gandi = {
      source = "go-gandi/gandi"
    }
  }
}

variable "labels" {
  description = "The new content of config/github/labels.yaml."
  type        = string
}

resource "terraform_data" "labels" {
  input = var.labels

  provisioner "local-exec" {
    command = "printf '%s' \"$LABELS\" > ../../config/github/labels.yaml"
    environment = {
      LABELS = var.labels
    }
  }
}
