# A helper module for stage 0's scenarios that plan again with the logs project's display name
# changed (logs-id-kept.tftest.hcl), not stage code: applied between two runs of stage 0, it
# rewrites the stage copy's config/gcp/org-setup/projects/core/log-0.yaml, which stage 0 reads
# with file(), with name set to the given name and everything else as it was, so the next run of
# the stage sees only that change. It uses only OpenTofu's built-in terraform_data and runs in
# the test's temporary tree (the stage copy is the working directory).

variable "project" {
  description = "The logs project's new display name (name in config/gcp/org-setup/projects/core/log-0.yaml)."
  type        = string
}

locals {
  path = "${path.cwd}/../../config/gcp/org-setup/projects/core/log-0.yaml"
  logs = yamldecode(file(local.path))
}

resource "terraform_data" "logs" {
  input = var.project

  provisioner "local-exec" {
    command = "printf '%s' \"$LOGS\" > \"$LOGS_PATH\""
    environment = {
      LOGS      = yamlencode(merge(local.logs, { name = var.project }))
      LOGS_PATH = local.path
    }
  }
}
