# A helper module for the scenario "A unit taken out of the configuration"
# (unit-taken-out.tftest.hcl), not stage code: applied between two runs of stage 1, it writes
# the stage copy's config/gcp/units.yaml, which stage 1 reads with file(), so the next run of
# the stage sees other units. It uses only OpenTofu's built-in terraform_data and runs in the
# test's temporary tree (the stage copy is the working directory).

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
