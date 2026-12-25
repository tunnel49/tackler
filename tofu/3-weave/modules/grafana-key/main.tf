# An access policy's key at Grafana Cloud, made when this object is and added to its secret. The key itself
# is in no plan or state (cmd/grafana-key): only whose it is, where it went and which year's it is.
variable "name" {
  description = "The access policy's name, which its keys' names begin with."
  type        = string
}

variable "policy" {
  description = "The access policy's ID at Grafana."
  type        = string
}

variable "region" {
  description = "The region of Grafana Cloud the access policy is in."
  type        = string
}

variable "secret" {
  description = "Where the key goes: projects/<project>/secrets/<name>."
  type        = string
}

resource "terraform_data" "this" {
  # A change of any of these makes a new key. year changes on 2 July, so the first plan after that shows
  # a new key. It lasts 18 months, so there is half a year to apply it, and the old one works until then.
  triggers_replace = {
    policy = var.policy
    secret = var.secret
    year   = formatdate("YYYY", timeadd(plantimestamp(), "-4380h"))
  }

  # It reads Tackler's Grafana key and the stage's access token from OpenTofu's own environment.
  provisioner "local-exec" {
    command = "go run ../../cmd/grafana-key -policy \"$POLICY\" -region \"$REGION\" -name \"$NAME\" -secret \"$SECRET\" -days 548"
    environment = {
      POLICY = var.policy
      REGION = var.region
      NAME   = var.name
      SECRET = var.secret
    }
  }
}
