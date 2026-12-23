# A service account's API key at Temporal Cloud, made when this object is and added to its secret. The key
# itself is in no plan or state (cmd/temporal-key): only whose it is, where it went and which year's it is.
variable "name" {
  description = "The service account's name, which its keys get too."
  type        = string
}

variable "account" {
  description = "The service account's ID at Temporal."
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
    account = var.account
    secret  = var.secret
    year    = formatdate("YYYY", timeadd(plantimestamp(), "-4380h"))
  }

  # It reads Tackler's Temporal key and the stage's access token from OpenTofu's own environment.
  provisioner "local-exec" {
    command = "go run ../../cmd/temporal-key -account \"$ACCOUNT\" -name \"$NAME\" -secret \"$SECRET\" -days 548"
    environment = {
      ACCOUNT = var.account
      NAME    = var.name
      SECRET  = var.secret
    }
  }
}
