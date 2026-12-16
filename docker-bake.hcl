variable "IMAGE_TAG" {
  default = "dev"
}

variable "IMAGE_REGISTRY" {
  default = "ghcr.io/berquerant/agent-skills"
}

variable "VERSION" {
  default = "dev"
}

function "gentags" {
  params = [image_name]
  result = ["${IMAGE_REGISTRY}/${image_name}:${IMAGE_TAG}"]
}

group "default" {
  targets = ["agent-skills-mcp"]
}

target "agent-skills-mcp" {
  context    = "mcp"
  dockerfile = "Dockerfile"
  args = {
    VERSION = "${VERSION}"
  }
  tags = gentags("agent-skills-mcp")
}
