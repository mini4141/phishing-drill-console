variable "region" {
  type    = string
  default = "ap-southeast-2"
}

variable "profile" {
  type    = string
  default = "phishing-drill-console-deployer"
}

variable "name" {
  description = "Prefix for every resource"
  type        = string
  default     = "phishing-drill-console"
}

variable "api_zip" {
  description = "Path to the built API Lambda bootstrap binary"
  type        = string
  default     = "../api/build/api/bootstrap"
}

variable "worker_zip" {
  description = "Path to the built worker Lambda bootstrap binary"
  type        = string
  default     = "../api/build/worker/bootstrap"
}
