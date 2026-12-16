# A helper module for stage 2's scenarios that plan again with changed projects (such as
# id-kept.tftest.hcl), not stage code: applied between two runs of stage 2, it removes and
# writes project files in the stage copy's config/gcp/project-factory/projects/, which stage 2
# reads with fileset() and file(), so the next run of the stage sees other projects. It uses only
# OpenTofu's built-in terraform_data and runs in the test's temporary tree (the stage copy is the
# working directory).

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

variable "remove" {
  description = "Project files to remove, as <unit>/<name>.yaml."
  type        = list(string)
  default     = []
}

variable "write" {
  description = "Project files to write, <unit>/<name>.yaml → content."
  type        = map(string)
  default     = {}
}

locals {
  commands = concat(
    [for f in var.remove : "rm -- \"$PROJECTS/${f}\""],
    [for f, content in var.write : "mkdir -p \"$PROJECTS/${dirname(f)}\" && printf '%s' '${base64encode(content)}' | base64 -d > \"$PROJECTS/${f}\""],
  )
}

resource "terraform_data" "projects" {
  input = { remove = var.remove, write = var.write }

  provisioner "local-exec" {
    command = join(" && ", local.commands)
    environment = {
      PROJECTS = "${path.cwd}/../../config/gcp/project-factory/projects"
    }
  }
}
