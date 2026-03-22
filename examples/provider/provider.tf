terraform {
  required_providers {
    latecron = {
      source  = "LateCron/latecron"
      version = "~> 0.1"
    }
  }
}

provider "latecron" {
  api_key = var.latecron_api_key
  # Or set LATECRON_API_KEY environment variable
}

variable "latecron_api_key" {
  type      = string
  sensitive = true
}
