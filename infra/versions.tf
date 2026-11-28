terraform {
  required_version = ">= 1.9"
  required_providers {
    aws     = { source = "hashicorp/aws", version = "~> 6.0" }
    random  = { source = "hashicorp/random", version = "~> 3.6" }
    archive = { source = "hashicorp/archive", version = "~> 2.7" }
  }
}

# State is local and gitignored (see .gitignore). Always the dedicated deployer profile.
provider "aws" {
  region  = var.region
  profile = var.profile

  default_tags {
    tags = {
      Project   = "phishing-drill-console"
      Ephemeral = "true"
      ManagedBy = "terraform"
      Owner     = "alvieirvansyah"
    }
  }
}
