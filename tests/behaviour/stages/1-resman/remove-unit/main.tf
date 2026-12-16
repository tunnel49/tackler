# A helper module for stage 1's scenarios that plan again with a unit taken out
# (unit-taken-out.tftest.hcl), not stage code: applied between two runs of stage 1, it removes
# the unit's directory from the stage copy's config/gcp/project-factory/folders/, which stage 1
# reads with fileset() and file(), so the next run of the stage sees the unit taken out. It uses
# only OpenTofu's built-in terraform_data and runs in the test's temporary tree (the stage copy is
# the working directory).

variable "unit" {
  description = "The unit whose directory is removed."
  type        = string
}

resource "terraform_data" "removed" {
  input = var.unit

  provisioner "local-exec" {
    command = "rm -r -- \"$FOLDERS/$UNIT\""
    environment = {
      FOLDERS = "${path.cwd}/../../config/gcp/project-factory/folders"
      UNIT    = var.unit
    }
  }
}
