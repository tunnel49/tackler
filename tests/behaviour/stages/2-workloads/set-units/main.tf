# A helper module for stage 2's scenarios that plan again with changed projects (such as
# id-kept.tftest.hcl), not stage code: applied between two runs of stage 2, it writes the stage
# copy's config/gcp/units.yaml, which stage 2 reads with file(), so the next run of the stage
# sees other projects. It uses only OpenTofu's built-in terraform_data and runs in the test's
# temporary tree (the stage copy is the working directory).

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

variable "units" {
  description = "The new content of config/gcp/units.yaml."
  type        = string
}

resource "terraform_data" "units" {
  input = var.units

  provisioner "local-exec" {
    command = "printf '%s' \"$UNITS\" > ../../config/gcp/units.yaml"
    environment = {
      UNITS = var.units
    }
  }
}
