# Comment-only change used to verify that a chore: commit on a root .tf file triggers both workflows but releases nothing.

terraform {
  required_version = ">= 1.9.0"
  required_providers {

    tls = {
      source  = "hashicorp/tls"
      version = ">= 4.0.4, < 5.0.0"
    }
  }
}
