variable "api_reserved_concurrency" {
  description = "Most API copies that may run at once. Leave unset until the account's Lambda quota allows reserving: AWS keeps 100 for the rest of the account, and new accounts start with less"
  type        = number
  default     = null
}

variable "image_tag" {
  description = "Tag (commit SHA) of the images the functions start from. Only used when they are created: afterwards the deploy workflow owns the image"
  type        = string

  validation {
    condition     = can(regex("^[0-9a-f]{40}$", var.image_tag))
    error_message = "The image tag must be a full commit SHA (40 characters): git rev-parse HEAD."
  }
}

variable "registration_enabled" {
  description = "Whether anyone may sign up. Reaches users only after an apply and a deploy"
  type        = bool
  default     = false
}
