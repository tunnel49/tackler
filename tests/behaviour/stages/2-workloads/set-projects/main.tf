# A helper module for stage 2's scenarios that plan again with a changed project
# (such as new-project-title.tftest.hcl), not stage code: applied between two runs of stage 2,
# it writes the stage copy's config/github/projects.yaml, which stage 2 reads with file(), so the
# next run of the stage sees another title. It uses only OpenTofu's built-in
# terraform_data and runs in the test's temporary tree (the stage copy is the working directory).

# The scenario file's stand-in provider "github" is offered to every run, this one too, and
# OpenTofu resolves the local name github in this module: it must name Tackler's provider, which
# the harness installs, not hashicorp/github. Nothing here uses it.
terraform {
  required_providers {
    github = {
      source = "tunnel49.local/tackler/github"
    }
  }
}

variable "projects" {
  description = "The new content of config/github/projects.yaml."
  type        = string
}

resource "terraform_data" "projects" {
  input = var.projects

  provisioner "local-exec" {
    command = "printf '%s' \"$PROJECTS\" > ../../config/github/projects.yaml"
    environment = {
      PROJECTS = var.projects
    }
  }
}
