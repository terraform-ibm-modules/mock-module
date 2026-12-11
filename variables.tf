# Module-only change used to verify that a module change triggers both the module and DA releases.

variable "name" {
  description = "Name of the SSH Key."
  type        = string
}

variable "resource_group_id" {
  description = "ID of resource group. If not specified, Default resource group used."
  type        = string
  default     = null
}

variable "tags" {
  description = "List of tags for the SSH Key."
  type        = list(string)
  default     = []
}
