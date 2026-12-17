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
  targets = ["agent-skills-mcp", "agent-skills-lint"]
}

target "agent-skills-mcp" {
  context    = "mcp"
  dockerfile = "Dockerfile"
  target     = "agent-skills-mcp"
  args = {
    VERSION = "${VERSION}"
  }
  tags = gentags("agent-skills-mcp")
}

target "agent-skills-lint" {
  context    = "mcp"
  dockerfile = "Dockerfile"
  target     = "agent-skills-lint"
  args = {
    VERSION = "${VERSION}"
  }
  tags = gentags("agent-skills-lint")
}
